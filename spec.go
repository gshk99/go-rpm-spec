package gorpmspec

import (
	"fmt"
	"os"
	"strings"
)

func GetRPMSpec(path string) (*Spec, error) {
	if !strings.HasSuffix(path, ".spec") {
		return nil, fmt.Errorf("file %q must have .spec extension")
	}

	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if info.IsDir() {
		return nil, fmt.Errorf("%s is a dir", path)
	}

	return parseSpecfile(path)
}

func NewRPMSpec() *Spec {
	return &Spec{}
}
