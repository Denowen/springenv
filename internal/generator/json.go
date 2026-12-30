package generator

import (
	"encoding/json"

	"github.com/Denowen/springenv/internal/model"
)

// GenerateJSON renders the ScanResult as deterministic indented JSON.
func GenerateJSON(result *model.ScanResult) (string, error) {
	if result == nil {
		return "{}", nil
	}
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data) + "\n", nil
}
