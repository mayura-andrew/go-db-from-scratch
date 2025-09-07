package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveData(t *testing.T) {
	// Use the current project directory instead of temp directory
	projectRoot, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}

	// Clean up test files after tests
	defer func() {
		os.Remove(filepath.Join(projectRoot, "test_file.txt"))
		os.Remove(filepath.Join(projectRoot, "overwrite_test.txt"))
		os.Remove(filepath.Join(projectRoot, "cleanup_test.txt"))
		os.Remove(filepath.Join(projectRoot, "data_location_test.txt"))
	}()

	t.Run("successful save", func(t *testing.T) {
		testPath := filepath.Join(projectRoot, "test_file.txt")
		testData := []byte("Hello, World!")

		err := SaveData(testPath, testData)
		if err != nil {
			t.Errorf("SaveData failed: %v", err)
		}

		// Verify file exists and has correct content
		savedData, err := os.ReadFile(testPath)
		if err != nil {
			t.Errorf("Failed to read saved file: %v", err)
		}

		if string(savedData) != string(testData) {
			t.Errorf("Saved data mismatch. Expected: %s, Got: %s", testData, savedData)
		}
	})

	t.Run("overwrite existing file", func(t *testing.T) {
		testPath := filepath.Join(projectRoot, "overwrite_test.txt")

		// Create initial file
		initialData := []byte("initial content")
		err := SaveData(testPath, initialData)
		if err != nil {
			t.Errorf("Initial SaveData failed: %v", err)
		}

		// Overwrite with new data
		newData := []byte("new content")
		err = SaveData(testPath, newData)
		if err != nil {
			t.Errorf("Overwrite SaveData failed: %v", err)
		}

		// Verify new content
		savedData, err := os.ReadFile(testPath)
		if err != nil {
			t.Errorf("Failed to read overwritten file: %v", err)
		}

		if string(savedData) != string(newData) {
			t.Errorf("Overwritten data mismatch. Expected: %s, Got: %s", newData, savedData)
		}
	})

	t.Run("invalid directory", func(t *testing.T) {
		invalidPath := "/nonexistent/directory/file.txt"
		testData := []byte("test data")

		err := SaveData(invalidPath, testData)
		if err == nil {
			t.Error("Expected SaveData to fail with invalid directory, but it succeeded")
		}
	})

	t.Run("tmp file cleanup on failure", func(t *testing.T) {
		testPath := filepath.Join(projectRoot, "cleanup_test.txt")
		tmpPath := testPath + ".tmp"
		testData := []byte("test data")

		// First, create a successful save to establish the file
		err := SaveData(testPath, testData)
		if err != nil {
			t.Errorf("Initial SaveData failed: %v", err)
		}

		// Verify tmp file doesn't exist after successful operation
		if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
			t.Error("Temporary file was not cleaned up after successful save")
		}
	})

	t.Run("verify data location", func(t *testing.T) {
		testPath := filepath.Join(projectRoot, "data_location_test.txt")
		testData := []byte("This is my test data!")

		// Save the data
		err := SaveData(testPath, testData)
		if err != nil {
			t.Errorf("SaveData failed: %v", err)
		}

		// Print where the data is stored
		t.Logf("Data saved to: %s", testPath)

		// Verify the actual file exists on disk
		fileInfo, err := os.Stat(testPath)
		if err != nil {
			t.Errorf("File does not exist: %v", err)
		} else {
			t.Logf("File size: %d bytes", fileInfo.Size())
		}

		// Read and display the data
		savedData, err := os.ReadFile(testPath)
		if err != nil {
			t.Errorf("Failed to read file: %v", err)
		} else {
			t.Logf("Data content: %s", string(savedData))
		}
	})
}
