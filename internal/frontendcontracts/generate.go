package frontendcontracts

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"go.laravel.com/web"
)

const (
	typesPath  = "resources/js/types/generated.d.ts"
	routesPath = "resources/js/utils/routes.generated.ts"
)

func Generate(root string, routes []web.Route, check bool) error {
	routeSource, err := RenderRouteTable(routes)
	if err != nil {
		return err
	}
	typeSource, err := RenderPresenterTypes("app/presenters")
	if err != nil {
		return fmt.Errorf("generate %s: %w", typesPath, err)
	}

	return errors.Join(
		updateFile(root, typesPath, typeSource, check),
		updateFile(root, routesPath, routeSource, check),
	)
}

func updateFile(root, name string, content []byte, check bool) error {
	path := filepath.Join(root, name)
	current, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read %s: %w", name, err)
	}
	if err == nil && bytes.Equal(current, content) {
		return nil
	}
	if check {
		return fmt.Errorf("%s is missing or stale; run go run . frontend:generate", name)
	}
	if err := writeFile(path, content); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}

	return nil
}

func writeFile(path string, content []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	// Replace in one step so a file watcher never reads a partially written output.
	file, err := os.CreateTemp(dir, ".frontend-generate-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	_, writeErr := file.Write(content)
	if err := errors.Join(writeErr, file.Chmod(0o644), file.Close()); err != nil {
		return err
	}

	return os.Rename(file.Name(), path)
}
