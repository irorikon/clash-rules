package main

import (
	"bytes"
	"testing"

	mihomoprovider "github.com/metacubex/mihomo/constant/provider"
	mrsprovider "github.com/metacubex/mihomo/rules/provider"
	"github.com/sagernet/sing-box/common/srs"
	router "github.com/v2fly/v2ray-core/v5/app/router/routercommon"
)

func TestListInfoMapToMRSPreservesCategories(t *testing.T) {
	listInfoMap := ListInfoMap{
		"APPLE": {GeoSite: &router.GeoSite{
			Domain: []*router.Domain{{Type: router.Domain_RootDomain, Value: "apple.example"}},
		}},
		"GOOGLE": {GeoSite: &router.GeoSite{
			Domain: []*router.Domain{{Type: router.Domain_RootDomain, Value: "google.example"}},
		}},
	}

	got, err := listInfoMap.ToMRS([]string{"apple", "google"})
	if err != nil {
		t.Fatalf("ToMRS() error = %v", err)
	}
	for _, category := range []string{"apple", "google"} {
		if _, ok := got[category+".mrs"]; !ok {
			t.Errorf("ToMRS() missing category file %q", category+".mrs")
		}
	}
	if len(got) != 2 {
		t.Errorf("ToMRS() generated %d files, want 2", len(got))
	}
}

func TestListInfoToMRS(t *testing.T) {
	list := &ListInfo{
		GeoSite: &router.GeoSite{
			Domain: []*router.Domain{
				{Type: router.Domain_Full, Value: "exact.example"},
				{Type: router.Domain_RootDomain, Value: "suffix.example"},
				{Type: router.Domain_Plain, Value: "keyword"},
				{Type: router.Domain_Regex, Value: "regexp"},
			},
		},
	}

	mrs, skipped, err := list.ToMRS()
	if err != nil {
		t.Fatalf("ToMRS() error = %v", err)
	}
	if skipped != 2 {
		t.Fatalf("ToMRS() skipped = %d, want 2", skipped)
	}

	var rules bytes.Buffer
	if err := mrsprovider.ConvertToMrs(mrs, mihomoprovider.Domain, mihomoprovider.MrsRule, &rules); err != nil {
		t.Fatalf("decoding generated MRS: %v", err)
	}
	if got, want := rules.String(), "+.suffix.example\nexact.example\n"; got != want {
		t.Fatalf("decoded MRS rules = %q, want %q", got, want)
	}
}

func TestListInfoToMRSRequiresSupportedRules(t *testing.T) {
	list := &ListInfo{GeoSite: &router.GeoSite{
		Domain: []*router.Domain{
			{Type: router.Domain_Plain, Value: "keyword"},
		},
	}}

	if _, _, err := list.ToMRS(); err == nil {
		t.Fatal("ToMRS() error = nil, want unsupported-only list error")
	}
}

func TestListInfoToSRS(t *testing.T) {
	list := &ListInfo{
		GeoSite: &router.GeoSite{
			Domain: []*router.Domain{
				{Type: router.Domain_Full, Value: "exact.example"},
				{Type: router.Domain_RootDomain, Value: "suffix.example"},
				{Type: router.Domain_Plain, Value: "keyword"},
				{Type: router.Domain_Regex, Value: `^regexp\.example$`},
			},
		},
	}

	encoded, err := list.ToSRS()
	if err != nil {
		t.Fatalf("ToSRS() error = %v", err)
	}

	decoded, err := srs.Read(bytes.NewReader(encoded), true)
	if err != nil {
		t.Fatalf("decoding generated SRS: %v", err)
	}
	if decoded.Version != srsRuleSetVersion {
		t.Fatalf("SRS version = %d, want %d", decoded.Version, srsRuleSetVersion)
	}
	if len(decoded.Options.Rules) != 1 {
		t.Fatalf("SRS rule count = %d, want 1", len(decoded.Options.Rules))
	}

	rule := decoded.Options.Rules[0].DefaultOptions
	if len(rule.Domain) != 1 || rule.Domain[0] != "exact.example" {
		t.Errorf("domain rules = %v, want [exact.example]", rule.Domain)
	}
	if len(rule.DomainSuffix) != 1 || rule.DomainSuffix[0] != "suffix.example" {
		t.Errorf("domain suffix rules = %v, want [suffix.example]", rule.DomainSuffix)
	}
	if len(rule.DomainKeyword) != 1 || rule.DomainKeyword[0] != "keyword" {
		t.Errorf("domain keyword rules = %v, want [keyword]", rule.DomainKeyword)
	}
	if len(rule.DomainRegex) != 1 || rule.DomainRegex[0] != `^regexp\.example$` {
		t.Errorf("domain regex rules = %v, want [^regexp\\.example$]", rule.DomainRegex)
	}
}

func TestListInfoToSRSRequiresSupportedRules(t *testing.T) {
	list := &ListInfo{GeoSite: &router.GeoSite{}}

	if _, err := list.ToSRS(); err == nil {
		t.Fatal("ToSRS() error = nil, want unsupported-only list error")
	}
}
