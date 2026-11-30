package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	mihomoprovider "github.com/metacubex/mihomo/constant/provider"
	"github.com/sagernet/sing-box/common/srs"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/option"
)

// srsRuleSetVersion is the sing-box rule-set version used for generated SRS
// files. Version 1 can be loaded by every sing-box release that supports
// binary rule-sets (1.8+) and only relies on the rule items used here.
const srsRuleSetVersion = C.RuleSetVersion1

var errNoSupportedSRSRules = errors.New("no supported rules")

// GenerateCategorizedSRS converts normalized category rule files to sing-box
// rule-set (SRS) files. Each input file contains one rule per line and is
// named <category>.rules. Domain categories use "<domain>" for exact matches
// and "+.<domain>" for suffix matches, CIDR categories use CIDR rules and the
// classical category uses "PROCESS-NAME,<name>" rules.
func GenerateCategorizedSRS(inputPath, outputPath string) error {
	if err := os.MkdirAll(outputPath, 0755); err != nil {
		return err
	}

	for _, category := range ruleCategories {
		inputFile := filepath.Join(inputPath, category.name+".rules")
		rules, err := os.ReadFile(inputFile)
		if err != nil {
			return fmt.Errorf("%s: %w", category.name, err)
		}

		ruleSet, skipped, err := buildCategorizedSRSRuleSet(category.behavior, rules)
		if err != nil {
			return fmt.Errorf("%s: %w", category.name, err)
		}
		if skipped > 0 {
			fmt.Printf("Notice: %s: skipped %d rule(s) not supported by sing-box SRS.\n", category.name, skipped)
		}

		var encoded bytes.Buffer
		if err := srs.Write(&encoded, ruleSet, srsRuleSetVersion); err != nil {
			return fmt.Errorf("%s: %w", category.name, err)
		}
		if err := validateSRSRuleSet(encoded.Bytes()); err != nil {
			return fmt.Errorf("%s: generated SRS failed validation: %w", category.name, err)
		}

		if err := os.WriteFile(filepath.Join(outputPath, category.name+".srs"), encoded.Bytes(), 0644); err != nil {
			return fmt.Errorf("%s: %w", category.name, err)
		}
	}

	return nil
}

// buildCategorizedSRSRuleSet converts normalized category rules to a sing-box
// rule-set. It returns the number of rules that had to be skipped because the
// corresponding category does not support them.
func buildCategorizedSRSRuleSet(behavior mihomoprovider.RuleBehavior, rules []byte) (option.PlainRuleSet, int, error) {
	var rule option.DefaultHeadlessRule
	skipped := 0

	for _, line := range strings.Split(string(rules), "\n") {
		value := strings.TrimSpace(line)
		if value == "" || strings.HasPrefix(value, "#") {
			continue
		}

		switch behavior {
		case mihomoprovider.IPCIDR:
			cidr, err := parseIPCIDRRule(value)
			if err != nil {
				return option.PlainRuleSet{}, skipped, fmt.Errorf("invalid IP-CIDR rule %q: %w", value, err)
			}
			rule.IPCIDR = append(rule.IPCIDR, cidr)
		case mihomoprovider.Classical:
			processName, ok := strings.CutPrefix(value, "PROCESS-NAME,")
			if !ok {
				skipped++
				continue
			}
			processName = strings.TrimSpace(processName)
			if processName == "" {
				continue
			}
			rule.ProcessName = append(rule.ProcessName, processName)
		default:
			if suffix, ok := strings.CutPrefix(value, "+."); ok {
				if err := validateDomainRule(suffix); err != nil {
					return option.PlainRuleSet{}, skipped, fmt.Errorf("invalid domain rule %q: %w", value, err)
				}
				rule.DomainSuffix = append(rule.DomainSuffix, suffix)
				continue
			}
			if err := validateDomainRule(value); err != nil {
				return option.PlainRuleSet{}, skipped, fmt.Errorf("invalid domain rule %q: %w", value, err)
			}
			rule.Domain = append(rule.Domain, value)
		}
	}

	if len(rule.Domain) == 0 && len(rule.DomainSuffix) == 0 && len(rule.IPCIDR) == 0 && len(rule.ProcessName) == 0 {
		return option.PlainRuleSet{}, skipped, errNoSupportedSRSRules
	}

	return option.PlainRuleSet{Rules: []option.HeadlessRule{{
		Type:           C.RuleTypeDefault,
		DefaultOptions: rule,
	}}}, skipped, nil
}

// parseIPCIDRRule validates a single CIDR rule and returns its canonical form.
func parseIPCIDRRule(value string) (string, error) {
	if prefix, err := netip.ParsePrefix(value); err == nil {
		return prefix.Masked().String(), nil
	}
	addr, err := netip.ParseAddr(value)
	if err != nil {
		return "", err
	}
	return addr.String(), nil
}

// validateDomainRule rejects values that cannot be used as sing-box domain
// or domain_suffix rule items.
func validateDomainRule(value string) error {
	if value == "" {
		return errors.New("empty domain")
	}
	if strings.ContainsAny(value, "/\\") {
		return errors.New("unexpected path separator")
	}
	if _, err := netip.ParseAddr(value); err == nil {
		return errors.New("IP address is not a domain")
	}
	if strings.IndexFunc(value, unicode.IsSpace) >= 0 {
		return errors.New("unexpected whitespace")
	}
	return nil
}

// validateSRSRuleSet decodes generated SRS bytes to make sure they contain
// readable rules.
func validateSRSRuleSet(data []byte) error {
	decoded, err := srs.Read(bytes.NewReader(data), true)
	if err != nil {
		return err
	}
	if len(decoded.Options.Rules) == 0 {
		return errors.New("contains no readable rules")
	}
	for _, rule := range decoded.Options.Rules {
		if !rule.IsValid() {
			return errors.New("contains an empty rule")
		}
	}
	return nil
}
