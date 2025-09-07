package main

import "encoding/binary"

// =====================================================================
// Utility Functions
// =====================================================================

func assert(condition bool, msg string) {
	if !condition {
		panic(msg)
	}
}

// =====================================================================
// Part 1,	B-Tree Data Structure & Node Accessors
// =====================================================================

// Node type constants
const (
	BNODE_NODE         = 1 // Internal node
	BNODE_LEAF         = 2 // Leaf node
	HEADER             = 4
	BTREE_PAGE_SIZE    = 4096
	BTREE_MAX_KEY_SIZE = 1000
	BTREE_MAX_VAL_SIZE = 3000
)

// BNode represents a B-Tree node as a raw byte page.
// This is a direct mapping of the on-disk format.
type BNode struct {
	data []byte
}

type BTree struct {
	// pointer (a nonzero page number)
	root uint64
	// callbacks for managing on-disk pages
	get func(uint64) BNode // dereference a pointer
	new func(BNode) uint64 // allocate a new page
	del func(uint64)       // deallocate a page
}

func init() {
	node1max := HEADER + 8 + 2 + 4 + BTREE_MAX_KEY_SIZE + BTREE_MAX_VAL_SIZE
	assert(node1max <= BTREE_PAGE_SIZE, "node size exceeds page size")
}

// Helper functions to access BNode fields

// btype returns the node type (BNODE_NODE for internal nodes, BNODE_LEAF for leaf nodes)
// Reads the first 2 bytes of the node header in little-endian format
func (n BNode) btype() uint16 {
	return binary.LittleEndian.Uint16(n.data)
}

// nkeys returns the number of keys stored in this node
// Reads bytes 2-4 of the node header in little-endian format
func (n BNode) nkeys() uint16 {
	return binary.LittleEndian.Uint16(n.data[2:4])
}

// setHeader initializes the node header with type and key count
// Sets the first 4 bytes: [node_type:2][nkeys:2]
// Must be called when creating or modifying a node
func (n BNode) setHeader(bytype uint16, nkeys uint16) {
	binary.LittleEndian.PutUint16(n.data[0:2], bytype)
	binary.LittleEndian.PutUint16(n.data[2:4], nkeys)
}

// getPrt returns the pointer (page number) to a child node at the given index
// Only used in internal nodes to reference child pages
// Each pointer is 8 bytes stored after the header
func (n BNode) getPrt(idx uint16) uint64 {
	assert(idx < n.nkeys(), "getPtr index out of bounds")
	pos := HEADER + 8*idx
	return binary.LittleEndian.Uint64(n.data[pos:])
}

// setPtr sets the pointer (page number) to a child node at the given index
// Used when building internal nodes to link to child pages
// Stores 8-byte page numbers in little-endian format
func (n BNode) setPtr(idx uint16, ptr uint64) {
	assert(idx < n.nkeys(), "setPtr index out of bounds")
	pos := HEADER + 8*idx
	binary.LittleEndian.PutUint64(n.data[pos:], ptr)
}

// offsetPos calculates the byte position where the offset for a given key index is stored
// Offsets start after header and all pointers: HEADER + 8*nkeys + 2*(idx-1)
// Each offset is 2 bytes indicating where the key-value data begins
func (n BNode) offsetPos(idx uint16) uint16 {
	assert(idx > 0 && idx <= n.nkeys(), "offsetPos index out of bounds")
	return HEADER + 8*n.nkeys() + 2*(idx-1)
}

// getOffset returns the byte offset where the key-value data for a given index starts
// Index 0 always has offset 0, others are read from the offset table
// Enables variable-length keys and values by tracking their positions
func (n BNode) getOffset(idx uint16) uint16 {
	if idx == 0 {
		return 0
	}
	return binary.LittleEndian.Uint16(n.data[n.offsetPos(idx):])
}

// setOffset stores the byte offset for where key-value data begins at a given index
// Used when building nodes to record where each key-value pair is located
// Critical for parsing variable-length data correctly
func (n BNode) setOffset(idx uint16, offset uint16) {
	binary.LittleEndian.PutUint16(n.data[n.offsetPos(idx):], offset)
}

// kvPos calculates the absolute byte position where key-value data starts for a given index
// Formula: HEADER + pointers_section + offsets_section + relative_offset
// Returns the exact location to read/write key-value data
func (n BNode) kvPos(idx uint16) uint16 {
	return HEADER + 8*n.nkeys() + 2*n.nkeys() + n.getOffset(idx)
}

// getKey extracts the key bytes for a given index
// Reads the key length from the first 2 bytes, then returns the key data
// Format at kvPos: [klen:2][vlen:2][key_data][value_data]
func (n BNode) getKey(idx uint16) []byte {
	assert(idx < n.nkeys(), "getKey index out of bounds")
	pos := n.kvPos(idx)
	klen := binary.LittleEndian.Uint16(n.data[pos:])
	return n.data[pos+4 : pos+4+klen]
}

// getVal extracts the value bytes for a given index
// Reads both key and value lengths, then returns the value data
// Value data comes after: [klen:2][vlen:2][key_data][value_data]
func (n BNode) getVal(idx uint16) []byte {
	assert(idx < n.nkeys(), "getVal index out of bounds")
	pos := n.kvPos(idx)
	klen := binary.LittleEndian.Uint16(n.data[pos:])
	vlen := binary.LittleEndian.Uint16(n.data[pos+2:])
	return n.data[pos+4+klen : pos+4+klen+vlen]
}

// nbytes returns the total number of bytes used by this node
// Calculated as the starting position of where the next key-value would go
// Used to determine if the node has space for more data
func (n BNode) nbytes() uint16 {
	return n.kvPos(n.nkeys())
}

// =====================================================================
// B-Tree Algorithms: Insertion, Deletion, Splitting, Merging
// =====================================================================
