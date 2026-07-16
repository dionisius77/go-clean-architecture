package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	yaml "gopkg.in/yaml.v3"
)

type ServiceConfig struct {
	Version  string `yaml:"version"`
	Lang     string `yaml:"lang"`
	Name     string `yaml:"name"`
	Category string `yaml:"category"`
	Contract struct {
		Config struct {
			OutputGrst string `yaml:"output-grst"`
		} `yaml:"config"`
		ProtoFiles []string `yaml:"proto-files"`
	} `yaml:"contract"`
	Dependencies struct {
		OutputGrst string   `yaml:"output-grst"`
		Services   []string `yaml:"services"`
	} `yaml:"dependencies"`
}

func main() {
	yamlPath := flag.String("config", "service.yaml", "Path to the service YAML file")
	flag.Parse()

	data, err := os.ReadFile(*yamlPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read YAML file: %v\n", err)
		os.Exit(1)
	}

	var cfg ServiceConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("failed to unmarshal service.yaml: %v", err)
	}

	contractDir := filepath.Join("services", cfg.Name, "contract")
	thirdPartyDir := "third_party"
	libProto := "lib/proto"
	grpcpbDir := filepath.Join(libProto, "grpcpb")
	swaggerDir := filepath.Join("services", cfg.Name, "swagger")
	noiseDir := filepath.Join(grpcpbDir, "github.com")

	if _, err := os.Stat(contractDir); os.IsNotExist(err) {
		log.Fatalf("contract directory does not exist: %s", contractDir)
	}

	sources := []string{}
	for _, p := range cfg.Contract.ProtoFiles {
		sources = append(sources, filepath.Join("services", cfg.Name, p))
	}

	args := []string{
		fmt.Sprintf("-I%s", contractDir),
		fmt.Sprintf("-I%s", thirdPartyDir),
		fmt.Sprintf("-I%s", libProto),
		fmt.Sprintf("--go_out=%s", grpcpbDir), "--go_opt=paths=source_relative",
		fmt.Sprintf("--go-grpc_out=%s", grpcpbDir), "--go-grpc_opt=paths=source_relative",
		fmt.Sprintf("--grpc-gateway_out=%s", grpcpbDir), "--grpc-gateway_opt=paths=source_relative",
		fmt.Sprintf("--validate_out=lang=go,paths=source_relative:%s", grpcpbDir),
		fmt.Sprintf("--openapiv2_out=%s", swaggerDir), "--openapiv2_opt=logtostderr=true",
	}
	args = append(args, sources...)

	fmt.Println("== protoc server ==")

	fmt.Println("🕑 Generating gRPC, gateway, validate, swagger...")
	if err := os.MkdirAll(grpcpbDir, 0o755); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(swaggerDir, 0o755); err != nil {
		log.Fatal(err)
	}

	cmd := exec.Command("protoc", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("failed to run protoc: %v", err)
	}
	fmt.Println("✅ Core proto generated")

	// ✅ Move *.pb.validate.go jika nyasar ke nested
	fmt.Println("🕑 Moving *.pb.validate.go from noiseDir if any...")
	err = filepath.Walk(noiseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if filepath.Ext(path) == ".go" && strings.HasSuffix(path, ".pb.validate.go") {
			dest := filepath.Join(grpcpbDir, filepath.Base(path))
			if err := os.Rename(path, dest); err != nil {
				log.Printf("failed to move %s: %v", path, err)
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✅ Moved *.pb.validate.go")

	// ✅ Remove noise dir jika ada
	fmt.Println("🕑 Removing noiseDir if exists")
	if err := os.RemoveAll(noiseDir); err != nil {
		log.Fatalf("failed to remove noiseDir: %v", err)
	}
	fmt.Println("✅ Removed noiseDir")

	// generate auth-options.proto
	authOptions := filepath.Join(libProto, "auth-options", "auth-options.proto")
	fmt.Println("🕑 Generating auth-options.proto")
	authArgs := []string{
		fmt.Sprintf("-I%s", libProto),
		fmt.Sprintf("-I%s", thirdPartyDir),
		fmt.Sprintf("--go_out=%s", libProto), "--go_opt=paths=source_relative",
		authOptions,
	}
	cmd = exec.Command("protoc", authArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("failed to generate auth-options.proto: %v", err)
	}
	fmt.Println("✅ auth-options.proto generated")

	// Generate dependencies
	for _, depPath := range cfg.Dependencies.Services {
		fmt.Printf("🕑 Generating client for %s\n", depPath)

		depData, err := os.ReadFile(depPath)
		if err != nil {
			log.Fatalf("failed to read dependency YAML %s: %v", depPath, err)
		}

		var depCfg ServiceConfig
		if err := yaml.Unmarshal(depData, &depCfg); err != nil {
			log.Fatalf("failed to unmarshal dependency YAML %s: %v", depPath, err)
		}

		depContractDir := filepath.Join(filepath.Dir(depPath), "contract")

		var depSources []string
		for _, f := range depCfg.Contract.ProtoFiles {
			depSources = append(depSources, filepath.Join(filepath.Dir(depPath), f))
		}

		clientArgs := []string{
			fmt.Sprintf("-I%s", depContractDir),
			fmt.Sprintf("-I%s", thirdPartyDir),
			fmt.Sprintf("-I%s", libProto),
			fmt.Sprintf("--go_out=%s", grpcpbDir), "--go_opt=paths=source_relative",
			fmt.Sprintf("--go-grpc_out=%s", grpcpbDir), "--go-grpc_opt=paths=source_relative",
		}
		clientArgs = append(clientArgs, depSources...)

		fmt.Println("\n== protoc client ==")

		cmd := exec.Command("protoc", clientArgs...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Fatalf("failed to generate client for %s: %v", depPath, err)
		}
		fmt.Printf("✅ client generated for %s\n", depPath)
	}

	fmt.Println("All done!")
}
