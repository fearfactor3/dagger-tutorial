// Package main is the Dagger CI pipeline for dagger-tutorial.
//
// Stages 1 and 2 run concurrently; 3 and 4 run sequentially after both pass:
//
//	┌─────────────────┐  ┌─────────────────────────┐
//	│ Stage 1: vet    │  │ Stage 2: test            │
//	│  go vet ./...   │  │  go test -v -race ./...  │
//	└────────┬────────┘  └────────────┬─────────────┘
//	         └──────────────┬─────────┘
//	              ┌─────────┴─────────┐
//	              │ Stage 3: build    │
//	              │  DockerBuild()    │
//	              └─────────┬─────────┘
//	              ┌─────────┴─────────┐
//	              │ Stage 4: publish  │
//	              │  skipped if no    │
//	              │  credentials set  │
//	              └───────────────────┘
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dagger.io/dagger"
	"golang.org/x/sync/errgroup"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	client, err := dagger.Connect(ctx, dagger.WithLogOutput(os.Stdout))
	if err != nil {
		return fmt.Errorf("connect dagger: %w", err)
	}
	defer func() { _ = client.Close() }()

	src := client.Host().Directory(".", dagger.HostDirectoryOpts{
		Exclude: []string{".git", "ci"},
		// Keeps ignored files, such as .env, out of the pipeline containers.
		Gitignore: true,
	})

	goBase := buildGoBase(client, src)

	// gctx is separate from ctx: errgroup cancels it after Wait returns,
	// but stages 3 and 4 still need a live ctx.
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error { return stageVet(gctx, goBase) })
	g.Go(func() error { return stageTest(gctx, goBase) })
	if err := g.Wait(); err != nil {
		return err
	}

	image, err := stageBuild(ctx, src)
	if err != nil {
		return err
	}

	return stagePublish(ctx, client, image)
}

// buildGoBase constructs the shared container used by stages 1 and 2.
// Named CacheVolumes persist the module and build caches across pipeline runs.
func buildGoBase(client *dagger.Client, src *dagger.Directory) *dagger.Container {
	return client.Container().
		From("golang:1.26").
		WithMountedCache("/go/pkg/mod", client.CacheVolume("go-mod-cache")).
		WithMountedCache("/root/.cache/go-build", client.CacheVolume("go-build-cache")).
		WithMountedDirectory("/src", src).
		WithWorkdir("/src").
		WithExec([]string{"go", "mod", "download"})
}

func stageVet(ctx context.Context, base *dagger.Container) error {
	if _, err := base.WithExec([]string{"go", "vet", "./..."}).Sync(ctx); err != nil {
		return fmt.Errorf("vet: %w", err)
	}
	fmt.Println("✓ vet passed")
	return nil
}

func stageTest(ctx context.Context, base *dagger.Container) error {
	out, err := base.
		WithExec([]string{"go", "test", "-v", "-race", "-count=1", "./..."}).
		Stdout(ctx)
	if err != nil {
		return fmt.Errorf("tests: %w", err)
	}
	fmt.Print(out)
	fmt.Println("✓ tests passed")
	return nil
}

// stageBuild drives the Dockerfile via Dagger — no docker CLI required.
func stageBuild(ctx context.Context, src *dagger.Directory) (*dagger.Container, error) {
	image := src.DockerBuild(dagger.DirectoryDockerBuildOpts{
		Dockerfile: "Dockerfile",
		BuildArgs: []dagger.BuildArg{
			{Name: "VERSION", Value: envOr("IMAGE_TAG", "dev")},
			{Name: "BUILD_TIME", Value: envOr("BUILD_TIME", time.Now().UTC().Format(time.RFC3339))},
			{Name: "GIT_COMMIT", Value: envOr("GIT_COMMIT", "unknown")},
		},
	})
	if _, err := image.Sync(ctx); err != nil {
		return nil, fmt.Errorf("docker build: %w", err)
	}
	fmt.Println("✓ docker build passed")
	return image, nil
}

// stagePublish pushes the image to the registry.
// The password is wrapped in a Dagger Secret so it never appears in logs.
// Skipped when REGISTRY, REGISTRY_USER, or REGISTRY_PASSWORD are unset.
func stagePublish(ctx context.Context, client *dagger.Client, image *dagger.Container) error {
	registry := os.Getenv("REGISTRY")
	user := os.Getenv("REGISTRY_USER")
	password := os.Getenv("REGISTRY_PASSWORD")

	if registry == "" || user == "" || password == "" {
		fmt.Println("⚑ publish skipped (REGISTRY / REGISTRY_USER / REGISTRY_PASSWORD not set)")
		return nil
	}

	ref := fmt.Sprintf("%s:%s", registry, envOr("IMAGE_TAG", "latest"))
	addr, err := image.
		WithRegistryAuth(registry, user, client.SetSecret("registry-password", password)).
		Publish(ctx, ref)
	if err != nil {
		return fmt.Errorf("publish: %w", err)
	}
	fmt.Printf("✓ published %s\n", addr)
	return nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
