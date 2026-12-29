// Copyright 2025 Colton Loftus
// SPDX-License-Identifier: AGPL-3.0-only

package piper

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExpandModelPath(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	modelName := "test_model"
	modelPath := filepath.Join(tempDir, modelName)
	modelJSONPath := modelPath + ".json"

	t.Run("both onnx and json files are present", func(t *testing.T) {
		err := os.WriteFile(modelPath, []byte("dummy ONNX model"), 0644)
		require.NoError(t, err)
		err = os.WriteFile(modelJSONPath, []byte("dummy JSON"), 0644)
		require.NoError(t, err)

		result, err := expandModelPath(modelName, tempDir)
		if err != nil || result != modelPath {
			t.Errorf("Expected %s, got %s, error: %v", modelPath, result, err)
		}
	})

	t.Run("missing onnx file", func(t *testing.T) {
		err := os.Remove(modelJSONPath) // remove the JSON file
		require.NoError(t, err)
		result, err := expandModelPath(modelName, tempDir)
		if err == nil || result != "" {
			t.Errorf("Expected error for missing JSON file, got: %v, result: %s", err, result)
		}
	})

	t.Run("model not found", func(t *testing.T) {
		result, err := expandModelPath("non_existent_model", tempDir)
		if err == nil || result != "" {
			t.Errorf("Expected error for non-existent model, got: %v, result: %s", err, result)
		}
	})

	t.Run("model in default directory", func(t *testing.T) {

		modelNameInDir := "another_model"
		modelPathInDir := filepath.Join(tempDir, modelNameInDir)
		modelJSONPathInDir := modelPathInDir + ".json"

		err := os.WriteFile(modelPathInDir, []byte("dummy ONNX model"), 0644)
		require.NoError(t, err)
		err = os.WriteFile(modelJSONPathInDir, []byte("dummy JSON"), 0644)
		require.NoError(t, err)

		result, err := expandModelPath(modelNameInDir, tempDir)
		if err != nil || result != modelPathInDir {
			t.Errorf("Expected %s, got %s, error: %v", modelPathInDir, result, err)
		}
	})
}
