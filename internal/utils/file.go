package utils

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// SaveBase64Image decodes a base64 string and saves it to the uploads directory.
// It returns the generated filename or an error.
func SaveBase64Image(base64String string) (string, error) {
	if base64String == "" {
		return "", nil
	}

	// Remove header if present (e.g., "data:image/png;base64,")
	if idx := strings.Index(base64String, ","); idx != -1 {
		base64String = base64String[idx+1:]
	}

	dec, err := base64.StdEncoding.DecodeString(base64String)
	if err != nil {
		return "", errors.New("invalid base64 string")
	}

	// Generate unique filename
	filename := fmt.Sprintf("%d_%d.png", time.Now().Unix(), time.Now().Nanosecond())
	if err := os.WriteFile(fmt.Sprintf("./uploads/%s", filename), dec, 0644); err != nil {
		return "", err
	}

	return filename, nil
}
