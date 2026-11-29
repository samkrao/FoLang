// Package main is the entry point for the fo-lang compiler frontend.
package main

import (
	"fmt"
	"os"

	"encoding/json"

	"strings"

	"github.com/akamensky/argparse"
	"github.com/samkrao/fo-lang/src/ast"
	"github.com/samkrao/fo-lang/src/preparser"
	"github.com/samkrao/fo-lang/src/scanlex"

	"github.com/samkrao/fo-lang/src/features"
)

func main() {
	parser := argparse.NewParser("fo-frontend", "FoLang frontend")

	help := parser.Flag("h", "help", &argparse.Options{
		Required: false,
		Help:     "Show help",
	})

	binary := parser.Flag("b", "Binary", &argparse.Options{
		Required: false,
		Help:     "Generate wire format",
	})

	fname := parser.String("f", "filename", &argparse.Options{
		Required: false,
		Help:     "File name",
	})

	tokenizeonly := parser.Flag("t", "tokonly", &argparse.Options{
		Required: false,
		Help:     "Tokenize only",
	})

	// Feature registry options
	featureAction := parser.String("F", "features", &argparse.Options{
		Required: false,
		Help:     "Feature operation: list, show, check",
	})

	featureSet := parser.String("s", "featureset", &argparse.Options{
		Required: false,
		Help:     "Feature set ID (e.g. featureset-6)",
	})

	evidenceFile := parser.String("e", "evidence", &argparse.Options{
		Required: false,
		Help:     "Feature evidence JSON file",
	})

	err := parser.Parse(os.Args)

	if err != nil {
		fmt.Fprint(os.Stderr, parser.Usage(err))
		os.Exit(1)
	}

	if *help {
		fmt.Print(parser.Usage(nil))
		return
	}

	// Handle features through the same argument parser.
	if *featureAction != "" {
		if err := runFeatures(
			*featureAction,
			*featureSet,
			*evidenceFile,
		); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
		return
	}

	if *fname == "" {
		fmt.Print(parser.Usage(nil))
		return
	}

	// Your existing compilation logic starts here.
	_ = binary

	file, source, status := preparser.FetchSource(*fname)

	if status == "success" {
		installDir, err := preparser.InstalledStandardArtifactPath()
		if err != nil {
			fmt.Println("Install folder not found!")
			os.Exit(1)
		}

		symbols := preparser.PreParse(installDir, *fname)
		stream := scanlex.NewTokenStream(source, file, &symbols.Operators)

		if *tokenizeonly {
			for {
				token := stream.Next()
				token.Println()

				if token.Kind == scanlex.EOF {
					break
				}
			}
			return
		}

		folParser := preparser.Init(*fname, installDir, symbols, stream)
		root := folParser.Parse()

		if len(folParser.InValidNodes) > 0 {
			for _, diagnostic := range folParser.InValidNodes {
				pos := diagnostic.GetSpan().Start
				invalidNode := diagnostic.(ast.InvalidSET)

				fmt.Fprintf(
					os.Stderr,
					"%s:%d:%d: error[%s]: %s\n",
					file,
					pos.Line,
					pos.Column,
					invalidNode.Code,
					invalidNode.InvalidReason,
				)
			}
			os.Exit(1)
		}

		fmt.Println(root)
		return
	}

	switch status {
	case "more":
		fmt.Println("More than one fol file present")
	case "both":
		fmt.Println("Project cannot be both Library and Application")
	case "fileread":
		fmt.Println("Entry file or Library Surface File not found")
	case "projectrootfolder":
		fmt.Println("Not a Project Root folder")
	default:
		fmt.Println("Unknown Error")
	}

	os.Exit(1)
}

func runFeatures(action, setID, evidencePath string) error {
	registry, err := features.Default()
	if err != nil {
		return err
	}

	switch action {
	case "list":
		for _, id := range registry.ListSets() {
			fmt.Println(id)
		}
		return nil

	case "show":
		if setID == "" {
			return fmt.Errorf("--featureset is required for show")
		}

		id := features.SetID(setID)

		set, ok := registry.GetSet(id)
		if !ok {
			return fmt.Errorf("unknown feature set: %s", id)
		}

		expanded, err := registry.Expand(id)
		if err != nil {
			return err
		}

		fmt.Println("Feature set:", id)

		if len(set.Includes) > 0 {
			ids := make([]string, len(set.Includes))

			for i, include := range set.Includes {
				ids[i] = string(include)
			}

			fmt.Println("Includes:", strings.Join(ids, ", "))
		}

		fmt.Printf("Effective features (%d):\n", len(expanded))

		for _, feature := range expanded {
			fmt.Printf("  %-31s %s\n", feature.ID, feature.Label)
		}

		return nil

	case "check":
		if setID == "" {
			return fmt.Errorf("--featureset is required for check")
		}

		if evidencePath == "" {
			return fmt.Errorf("--evidence is required for check")
		}

		data, err := os.ReadFile(evidencePath)
		if err != nil {
			return err
		}

		var evidence []features.Evidence

		if err := json.Unmarshal(data, &evidence); err != nil {
			return fmt.Errorf("parse evidence: %w", err)
		}

		report, err := registry.Validate(
			features.SetID(setID),
			evidence,
		)
		if err != nil {
			return err
		}

		output, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return err
		}

		fmt.Println(string(output))

		if !report.OK() {
			return fmt.Errorf(
				"%d unsupported/unmapped constructs",
				len(report.Violations),
			)
		}

		return nil

	default:
		return fmt.Errorf(
			"invalid feature operation %q; expected list, show, or check",
			action,
		)
	}
}
