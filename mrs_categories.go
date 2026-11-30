package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	mihomoprovider "github.com/metacubex/mihomo/constant/provider"
	mrsprovider "github.com/metacubex/mihomo/rules/provider"
)

// ruleCategory describes a published rule category. Categories with
// generateMRS set are also converted to Clash MRS files; categories with
// classical behavior contain process rules and are only published as Clash
// Rule Provider and sing-box SRS files.
type ruleCategory struct {
	name        string
	behavior    mihomoprovider.RuleBehavior
	generateMRS bool
}

var ruleCategories = []ruleCategory{
	{name: "apple", behavior: mihomoprovider.Domain, generateMRS: true},
	{name: "applications", behavior: mihomoprovider.Classical},
	{name: "cncidr", behavior: mihomoprovider.IPCIDR, generateMRS: true},
	{name: "direct", behavior: mihomoprovider.Domain, generateMRS: true},
	{name: "gfw", behavior: mihomoprovider.Domain, generateMRS: true},
	{name: "google", behavior: mihomoprovider.Domain, generateMRS: true},
	{name: "greatfire", behavior: mihomoprovider.Domain, generateMRS: true},
	{name: "icloud", behavior: mihomoprovider.Domain, generateMRS: true},
	{name: "lancidr", behavior: mihomoprovider.IPCIDR, generateMRS: true},
	{name: "private", behavior: mihomoprovider.Domain, generateMRS: true},
	{name: "proxy", behavior: mihomoprovider.Domain, generateMRS: true},
	{name: "reject", behavior: mihomoprovider.Domain, generateMRS: true},
	{name: "telegramcidr", behavior: mihomoprovider.IPCIDR, generateMRS: true},
	{name: "tld-not-cn", behavior: mihomoprovider.Domain, generateMRS: true},
}

// GenerateCategorizedMRS converts normalized category rule files to Clash
// MRS. Each input file contains one domain or CIDR rule per line and is named
// <category>.rules. Classical categories are skipped because MRS is not
// generated for them.
func GenerateCategorizedMRS(inputPath, outputPath string) error {
	if err := os.MkdirAll(outputPath, 0755); err != nil {
		return err
	}

	for _, category := range ruleCategories {
		if !category.generateMRS {
			continue
		}

		inputFile := filepath.Join(inputPath, category.name+".rules")
		rules, err := os.ReadFile(inputFile)
		if err != nil {
			return fmt.Errorf("%s: %w", category.name, err)
		}
		if len(bytes.TrimSpace(rules)) == 0 {
			return fmt.Errorf("%s: no rules to convert", category.name)
		}

		var mrs bytes.Buffer
		if err := mrsprovider.ConvertToMrs(rules, category.behavior, mihomoprovider.TextRule, &mrs); err != nil {
			return fmt.Errorf("%s: %w", category.name, err)
		}

		var decodedRules bytes.Buffer
		if err := mrsprovider.ConvertToMrs(mrs.Bytes(), category.behavior, mihomoprovider.MrsRule, &decodedRules); err != nil {
			return fmt.Errorf("%s: generated MRS failed validation: %w", category.name, err)
		}
		if len(bytes.TrimSpace(decodedRules.Bytes())) == 0 {
			return fmt.Errorf("%s: generated MRS contains no readable rules", category.name)
		}

		if err := os.WriteFile(filepath.Join(outputPath, category.name+".mrs"), mrs.Bytes(), 0644); err != nil {
			return fmt.Errorf("%s: %w", category.name, err)
		}
	}

	return nil
}
