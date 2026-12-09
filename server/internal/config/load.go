package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"
)

func LoadControl(path string) (ControlConfig, error) {
	file, err := loadFile(path)
	if err != nil {
		return ControlConfig{}, err
	}

	if file.Control == nil {
		return ControlConfig{}, errMissingControlSection
	}

	file.Control.applyDefaults()

	err = file.Control.validate()
	if err != nil {
		return ControlConfig{}, err
	}

	return *file.Control, nil
}

func DefaultControl() ControlConfig {
	cfg := ControlConfig{}
	cfg.applyDefaults()

	return cfg
}

func LoadEgress(path string) (EgressConfig, error) {
	file, err := loadFile(path)
	if err != nil {
		return EgressConfig{}, err
	}

	if file.Egress == nil {
		return EgressConfig{}, errMissingEgressSection
	}

	file.Egress.applyDefaults()

	err = file.Egress.validate()
	if err != nil {
		return EgressConfig{}, err
	}

	return *file.Egress, nil
}

func DefaultEgress() EgressConfig {
	cfg := EgressConfig{}
	cfg.applyDefaults()

	return cfg
}

func loadFile(path string) (File, error) {
	fileHandle, err := os.Open(filepath.Clean(path))
	if err != nil {
		return File{}, fmt.Errorf("read config file: %w", err)
	}
	defer func() { _ = fileHandle.Close() }()

	raw, err := io.ReadAll(io.LimitReader(fileHandle, maxConfigFileBytes+1))
	if err != nil {
		return File{}, fmt.Errorf("read config file: %w", err)
	}

	return decodeFile(raw)
}

func decodeFile(raw []byte) (File, error) {
	if len(raw) > maxConfigFileBytes {
		return File{}, errConfigTooLarge
	}

	if !utf8.Valid(raw) {
		return File{}, errInvalidConfigUTF8
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()

	var file File

	err := decoder.Decode(&file)
	if err != nil {
		return File{}, fmt.Errorf("decode config: %w", err)
	}

	var extra any

	err = decoder.Decode(&extra)
	if err == nil {
		return File{}, errUnexpectedTrailingJSON
	}

	if !errors.Is(err, io.EOF) {
		return File{}, fmt.Errorf("decode trailing config: %w", err)
	}

	if file.ConfigVersion != Version {
		return File{}, fmt.Errorf("%w: must be %q", errInvalidConfigVersion, Version)
	}

	return file, nil
}
