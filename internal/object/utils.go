package object

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path"

	"github.com/goccy/go-yaml"
)

// BuildObject builds an object either by a file (JSON or YAML) or from a property object.
// filePath parameter is used to the path of the JSON or YAML file.
// propertyObject is an object built by properties.
func BuildObject[T any](filePath string, propertyObject *T) (*T, error) {
	if filePath != "" {
		return buildObjectFromFile[T](filePath)
	}
	if propertyObject != nil {
		return buildObjectFromProperties(propertyObject)
	}
	return nil, errors.New("invalid property object")
}

func buildObjectFromFile[T any](filePath string) (*T, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = f.Close()
	}()

	object := new(T)
	switch path.Ext(filePath) {
	case ".json":
		err = json.NewDecoder(f).Decode(&object)
	case ".yaml", ".yml":
		err = yaml.NewDecoder(f).Decode(object)
	default:
		return nil, errors.New("unsupported file format")
	}
	if err != nil {
		return nil, err
	}
	return object, nil
}

func buildObjectFromProperties[T any](propertyObject *T) (*T, error) {
	buf := new(bytes.Buffer)
	if err := json.NewEncoder(buf).Encode(propertyObject); err != nil {
		return nil, err
	}
	object := new(T)
	if err := json.NewDecoder(buf).Decode(&object); err != nil {
		return nil, err
	}
	return object, nil
}
