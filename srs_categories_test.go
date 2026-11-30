package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	mihomoprovider "github.com/metacubex/mihomo/constant/provider"
	"github.com/sagernet/sing-box/common/srs"
)

// categorySampleRules returns a valid sample rule file content for a category.
func categorySampleRules(category ruleCategory) string {
	switch category.behavior {
	case mihomoprovider.IPCIDR:
		return "192.0.2.0/24\n"
	case mihomoprovider.Classical:
		return "PROCESS-NAME,frpc\n"
	default:
		return "example.test\n+.suffix.example\n"
	}
}

// writeCategorySampleRules writes sample rule files for every category.
func writeCategorySampleRules(t *testing.T, inputPath string, overwrite map[string]string) {
	t.Helper()
	for _, category := range ruleCategories {
		rule := categorySampleRules(category)
		if custom, ok := overwrite[category.name]; ok {
			rule = custom
		}
		if err := os.WriteFile(filepath.Join(inputPath, category.name+".rules"), []byte(rule), 0600); err != nil {
			t.Fatalf("writing input for %s: %v", category.name, err)
		}
	}
}

func TestGenerateCategorizedSRS(t *testing.T) {
	inputPath := t.TempDir()
	outputPath := t.TempDir()

	writeCategorySampleRules(t, inputPath, nil)

	if err := GenerateCategorizedSRS(inputPath, outputPath); err != nil {
		t.Fatalf("GenerateCategorizedSRS() error = %v", err)
	}

	for _, category := range ruleCategories {
		encoded, err := os.ReadFile(filepath.Join(outputPath, category.name+".srs"))
		if err != nil {
			t.Errorf("reading generated %s: %v", category.name, err)
			continue
		}

		decoded, err := srs.Read(bytes.NewReader(encoded), true)
		if err != nil {
			t.Errorf("decoding generated %s SRS: %v", category.name, err)
			continue
		}
		if decoded.Version != srsRuleSetVersion {
			t.Errorf("%s SRS version = %d, want %d", category.name, decoded.Version, srsRuleSetVersion)
		}
		if len(decoded.Options.Rules) != 1 {
			t.Errorf("%s SRS rule count = %d, want 1", category.name, len(decoded.Options.Rules))
			continue
		}

		rule := decoded.Options.Rules[0].DefaultOptions
		switch category.behavior {
		case mihomoprovider.IPCIDR:
			if len(rule.IPCIDR) != 1 || rule.IPCIDR[0] != "192.0.2.0/24" {
				t.Errorf("%s IP-CIDR rules = %v, want [192.0.2.0/24]", category.name, rule.IPCIDR)
			}
		case mihomoprovider.Classical:
			if len(rule.ProcessName) != 1 || rule.ProcessName[0] != "frpc" {
				t.Errorf("%s process rules = %v, want [frpc]", category.name, rule.ProcessName)
			}
		default:
			if len(rule.Domain) != 1 || rule.Domain[0] != "example.test" {
				t.Errorf("%s domain rules = %v, want [example.test]", category.name, rule.Domain)
			}
			if len(rule.DomainSuffix) != 1 || rule.DomainSuffix[0] != "suffix.example" {
				t.Errorf("%s domain suffix rules = %v, want [suffix.example]", category.name, rule.DomainSuffix)
			}
		}
	}
}

func TestGenerateCategorizedSRSRequiresEveryCategory(t *testing.T) {
	if err := GenerateCategorizedSRS(t.TempDir(), t.TempDir()); err == nil {
		t.Fatal("GenerateCategorizedSRS() error = nil, want missing input error")
	}
}

func TestGenerateCategorizedSRSRejectsInvalidRules(t *testing.T) {
	inputPath := t.TempDir()
	outputPath := t.TempDir()

	writeCategorySampleRules(t, inputPath, map[string]string{"apple": "invalid/domain\n"})

	if err := GenerateCategorizedSRS(inputPath, outputPath); err == nil {
		t.Fatal("GenerateCategorizedSRS() error = nil, want invalid rule error")
	}
}

func TestGenerateCategorizedSRSRejectsInvalidCIDRRules(t *testing.T) {
	inputPath := t.TempDir()
	outputPath := t.TempDir()

	writeCategorySampleRules(t, inputPath, map[string]string{"cncidr": "192.0.2.0/33\n"})

	if err := GenerateCategorizedSRS(inputPath, outputPath); err == nil {
		t.Fatal("GenerateCategorizedSRS() error = nil, want invalid CIDR error")
	}
}

func TestGenerateCategorizedSRSRequiresSupportedRules(t *testing.T) {
	inputPath := t.TempDir()
	outputPath := t.TempDir()

	writeCategorySampleRules(t, inputPath, map[string]string{"apple": "# example.test\n"})

	if err := GenerateCategorizedSRS(inputPath, outputPath); err == nil {
		t.Fatal("GenerateCategorizedSRS() error = nil, want no supported rules error")
	}
}
