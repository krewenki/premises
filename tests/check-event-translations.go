// Check that every EventCode has a status message in each frontend locale.
// Run from the repository root with go run ./tests/check-event-translations.go.
package main

import (
	"encoding/json"
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	log.SetFlags(0)
	pkg, err := importer.ForCompiler(token.NewFileSet(), "source", nil).Import("./backend/common/entity")
	if err != nil {
		log.Fatal(err)
	}
	scope := pkg.Scope()
	eventCode := scope.Lookup("EventCode")
	if eventCode == nil {
		log.Fatal("EventCode type not found")
	}

	var codes []*types.Const
	for _, name := range scope.Names() {
		c, ok := scope.Lookup(name).(*types.Const)
		if ok && types.Identical(c.Type(), eventCode.Type()) {
			codes = append(codes, c)
		}
	}
	if len(codes) == 0 {
		log.Fatal("no EventCode constants found")
	}

	locales, err := filepath.Glob("frontend/src/i18n/*.json")
	if err != nil {
		log.Fatal(err)
	}
	if len(locales) == 0 {
		log.Fatal("no frontend locales found")
	}

	missing := false
	for _, path := range locales {
		data, err := os.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		var messages map[string]any
		if err := json.Unmarshal(data, &messages); err != nil {
			log.Fatalf("%s: %v", path, err)
		}
		for _, code := range codes {
			key := "status.code_" + code.Val().ExactString()
			message, _ := messages[key].(string)
			if strings.TrimSpace(message) == "" {
				log.Printf("%s: missing translation for %s (%s)", path, code.Name(), key)
				missing = true
			}
		}
	}
	if missing {
		os.Exit(1)
	}
	fmt.Printf("Checked %d event codes in %d locales\n", len(codes), len(locales))
}
