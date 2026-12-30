package cssparser_test

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
)

type fixtureFile struct {
	FormatVersion int              `json:"format_version"`
	Group         string           `json:"group"`
	Cases         []map[string]any `json:"cases"`
}

func loadConformanceGroups(t *testing.T) map[string][]map[string]any {
	t.Helper()
	dir := filepath.Join("testdata", "conformance")
	if comparison := os.Getenv("CSS_COMPARISON_DIR"); comparison != "" {
		dir = comparison
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read conformance fixtures dir %s: %v", dir, err)
	}
	groups := make(map[string][]map[string]any)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("read fixture %s: %v", e.Name(), err)
		}
		var ff fixtureFile
		if err := json.Unmarshal(raw, &ff); err != nil {
			t.Fatalf("unmarshal fixture %s: %v", e.Name(), err)
		}
		groups[ff.Group] = ff.Cases
	}
	if len(groups) == 0 {
		t.Fatal("no conformance fixture JSON files found")
	}
	return groups
}

func TestConformanceFixtures(t *testing.T) {
	groups := loadConformanceGroups(t)
	names := make([]string, 0, len(groups))
	for g := range groups {
		names = append(names, g)
	}
	sort.Strings(names)

	total := 0
	for _, group := range names {
		if group == "differences" {
			// The port differs from PHP on purpose there: TestConformanceDifferences checks both sides.
			continue
		}
		cases := groups[group]
		t.Run(group, func(t *testing.T) {
			for _, tc := range cases {
				id, _ := tc["id"].(string)
				total++
				t.Run(id, func(t *testing.T) {
					runConformanceCase(t, tc)
				})
			}
		})
	}
	t.Logf("verified %d conformance cases across %d groups", total, len(names))
}

// computeConformanceCase runs one fixture case through the port and returns what the port
// produced, in the shape of the fixture's `out`.
func computeConformanceCase(t *testing.T, tc map[string]any) map[string]any {
	t.Helper()
	op, _ := tc["op"].(string)
	var got map[string]any

	switch op {
	case "parse":
		css := extractCSS(t, tc)
		settings := buildTestSettings(tc["settings"])
		lineNumber := 1
		if ln, ok := tc["line_number"].(float64); ok {
			lineNumber = int(ln)
		}
		doc, err := cssparser.NewParser(css, settings, lineNumber).Parse()
		if err != nil {
			got = encodeGoError(err)
		} else {
			def, err1 := doc.Render(cssparser.NewOutputFormat())
			cmp, err2 := doc.Render(cssparser.NewCompactOutputFormat())
			prt, err3 := doc.Render(cssparser.NewPrettyOutputFormat())
			if err1 != nil {
				got = encodeGoError(err1)
			} else if err2 != nil {
				got = encodeGoError(err2)
			} else if err3 != nil {
				got = encodeGoError(err3)
			} else {
				got = map[string]any{
					"ok":  true,
					"ast": encodeGoListItem(doc),
					"rendered": map[string]any{
						"default": def,
						"compact": cmp,
						"pretty":  prt,
					},
				}
			}
		}

	case "format":
		css := extractCSS(t, tc)
		settings := buildTestSettings(tc["settings"])
		fmtCfg := buildTestOutputFormat(tc["format"])
		doc, err := cssparser.NewParser(css, settings).Parse()
		if err == nil {
			if muts, ok := tc["mutations"].([]any); ok {
				for _, m := range muts {
					if err = applyTestMutation(doc, m.(map[string]any)); err != nil {
						break
					}
				}
			}
		}
		if err != nil {
			got = encodeGoError(err)
		} else {
			rendered, rerr := doc.Render(fmtCfg)
			if rerr != nil {
				got = encodeGoError(rerr)
			} else {
				got = map[string]any{
					"ok":       true,
					"rendered": rendered,
				}
			}
		}

	case "specificity":
		mode, _ := tc["mode"].(string)
		if mode == "" {
			mode = "selector"
		}
		switch mode {
		case "selector":
			raw, _ := tc["selector"].(string)
			isKF, _ := tc["keyframe"].(bool)
			var valid bool
			var verr error
			if isKF {
				valid, verr = cssparser.IsValidKeyframeSelector(raw)
			} else {
				valid, verr = cssparser.IsValidSelector(raw)
			}
			if verr != nil {
				got = encodeGoError(verr)
				break
			}
			var sel *cssparser.Selector
			var err error
			if isKF {
				sel, err = cssparser.NewKeyframeSelector(raw)
			} else {
				sel, err = cssparser.NewSelector(raw)
			}
			if err != nil {
				got = encodeGoError(err)
				got["is_valid"] = valid
			} else {
				rendered, _ := sel.Render(cssparser.NewOutputFormat())
				got = map[string]any{
					"ok":          true,
					"is_valid":    valid,
					"specificity": float64(sel.Specificity()),
					"rendered":    rendered,
					"selector":    encodeGoSelector(sel),
				}
			}

		case "document_filter":
			css := extractCSS(t, tc)
			doc, err := cssparser.NewParser(css, buildTestSettings(tc["settings"])).Parse()
			if err != nil {
				t.Fatalf("unexpected parse error: %v", err)
			}
			var sels []*cssparser.Selector
			if search, ok := tc["search"].(string); ok {
				sels = doc.SelectorsBySpecificity(search)
			} else {
				sels = doc.SelectorsBySpecificity()
			}
			outSels := make([]any, 0, len(sels))
			for _, s := range sels {
				r, _ := s.Render(cssparser.NewOutputFormat())
				outSels = append(outSels, map[string]any{
					"rendered":    r,
					"specificity": float64(s.Specificity()),
				})
			}
			got = map[string]any{
				"ok":        true,
				"selectors": outSels,
			}

		default:
			t.Fatalf("unknown specificity mode: %s", mode)
		}

	case "query":
		css := extractCSS(t, tc)
		doc, err := cssparser.NewParser(css, buildTestSettings(tc["settings"])).Parse()
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		query, _ := tc["query"].(string)
		switch query {
		case "all_declaration_blocks":
			blocks := doc.AllDeclarationBlocks()
			out := make([]any, 0, len(blocks))
			for _, b := range blocks {
				r, err := b.Render(cssparser.NewOutputFormat())
				if err != nil {
					t.Fatalf("render block: %v", err)
				}
				out = append(out, r)
			}
			got = map[string]any{"ok": true, "blocks": out}

		case "all_rule_sets":
			sets := doc.AllRuleSets()
			out := make([]any, 0, len(sets))
			for _, rs := range sets {
				r, err := rs.Render(cssparser.NewOutputFormat())
				if err != nil {
					t.Fatalf("render rule set: %v", err)
				}
				out = append(out, r)
			}
			got = map[string]any{"ok": true, "rule_sets": out}

		case "all_values":
			inFunc, _ := tc["search_in_function_arguments"].(bool)
			var vals []cssparser.Value
			if pattern, ok := tc["pattern"].(string); ok {
				vals = doc.AllValues(nil, inFunc, pattern)
			} else {
				vals = doc.AllValues(nil, inFunc)
			}
			out := make([]any, 0, len(vals))
			for _, v := range vals {
				out = append(out, encodeGoValue(v))
			}
			got = map[string]any{"ok": true, "values": out}

		case "declarations":
			blockIdx := 0
			if bi, ok := tc["block_index"].(float64); ok {
				blockIdx = int(bi)
			}
			blocks := doc.AllDeclarationBlocks()
			if blockIdx >= len(blocks) {
				t.Fatalf("no declaration block at index %d", blockIdx)
			}
			var decls []*cssparser.Declaration
			var assocSrc map[string]*cssparser.Declaration
			if pattern, ok := tc["pattern"].(string); ok {
				decls = blocks[blockIdx].Declarations(pattern)
				assocSrc = blocks[blockIdx].DeclarationsAssociative(pattern)
			} else {
				decls = blocks[blockIdx].Declarations()
				assocSrc = blocks[blockIdx].DeclarationsAssociative()
			}
			outDecls := make([]any, 0, len(decls))
			for _, d := range decls {
				outDecls = append(outDecls, encodeGoDeclaration(d))
			}
			assoc := make(map[string]any)
			for k, d := range assocSrc {
				r, err := d.Render(cssparser.NewOutputFormat())
				if err != nil {
					t.Fatalf("render decl: %v", err)
				}
				assoc[k] = r
			}
			got = map[string]any{
				"ok":           true,
				"declarations": outDecls,
				"associative":  assoc,
			}

		default:
			t.Fatalf("unknown query: %s", query)
		}

	case "mutate":
		css := extractCSS(t, tc)
		settings := buildTestSettings(tc["settings"])
		fmtCfg := buildTestOutputFormat(tc["format"])
		doc, err := cssparser.NewParser(css, settings).Parse()
		if err == nil {
			if muts, ok := tc["mutations"].([]any); ok {
				for _, m := range muts {
					if err = applyTestMutation(doc, m.(map[string]any)); err != nil {
						break
					}
				}
			}
		}
		if err != nil {
			got = encodeGoError(err)
		} else {
			rendered, rerr := doc.Render(fmtCfg)
			if rerr != nil {
				got = encodeGoError(rerr)
			} else {
				got = map[string]any{
					"ok":       true,
					"ast":      encodeGoListItem(doc),
					"rendered": rendered,
				}
			}
		}

	default:
		t.Fatalf("unknown op: %s", op)
	}
	return got
}

func runConformanceCase(t *testing.T, tc map[string]any) {
	t.Helper()
	want, _ := tc["out"].(map[string]any)
	assertFixtureEqual(t, want, computeConformanceCase(t, tc))
}

func extractCSS(t *testing.T, tc map[string]any) string {
	t.Helper()
	if b64, ok := tc["css_base64"].(string); ok {
		raw, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			t.Fatalf("decode css_base64: %v", err)
		}
		return string(raw)
	}
	css, _ := tc["css"].(string)
	return css
}

func buildTestSettings(raw any) *cssparser.Settings {
	s := cssparser.NewSettings()
	cfg, ok := raw.(map[string]any)
	if !ok {
		return s
	}
	if v, ok := cfg["lenient"].(bool); ok {
		if !v {
			s.BeStrict()
		} else {
			s.WithLenientParsing(true)
		}
	}
	if v, ok := cfg["default_charset"].(string); ok {
		s.WithDefaultCharset(v)
	}
	if v, ok := cfg["multibyte"].(bool); ok {
		s.WithMultibyteSupport(v)
	}
	return s
}

func buildTestOutputFormat(raw any) *cssparser.OutputFormat {
	cfg, ok := raw.(map[string]any)
	if !ok {
		return cssparser.NewOutputFormat()
	}
	var f *cssparser.OutputFormat
	switch preset, _ := cfg["preset"].(string); preset {
	case "compact":
		f = cssparser.NewCompactOutputFormat()
	case "pretty":
		f = cssparser.NewPrettyOutputFormat()
	default:
		f = cssparser.NewOutputFormat()
	}
	if v, ok := cfg["string_quoting_type"].(string); ok {
		f.SetStringQuotingType(v)
	}
	if v, ok := cfg["rgb_hash_notation"].(bool); ok {
		f.SetRGBHashNotation(v)
	}
	if v, ok := cfg["semicolon_after_last_rule"].(bool); ok {
		f.SetSemicolonAfterLastRule(v)
	}
	if v, ok := cfg["space_after_rule_name"].(string); ok {
		f.SetSpaceAfterRuleName(v)
	}
	if v, ok := cfg["space_before_rules"].(string); ok {
		f.SetSpaceBeforeRules(v)
	}
	if v, ok := cfg["space_after_rules"].(string); ok {
		f.SetSpaceAfterRules(v)
	}
	if v, ok := cfg["space_between_rules"].(string); ok {
		f.SetSpaceBetweenRules(v)
	}
	if v, ok := cfg["space_before_blocks"].(string); ok {
		f.SetSpaceBeforeBlocks(v)
	}
	if v, ok := cfg["space_after_blocks"].(string); ok {
		f.SetSpaceAfterBlocks(v)
	}
	if v, ok := cfg["space_between_blocks"].(string); ok {
		f.SetSpaceBetweenBlocks(v)
	}
	if v, ok := cfg["before_at_rule_block"].(string); ok {
		f.SetBeforeAtRuleBlock(v)
	}
	if v, ok := cfg["after_at_rule_block"].(string); ok {
		f.SetAfterAtRuleBlock(v)
	}
	if v, ok := cfg["space_before_selector_separator"].(string); ok {
		f.SetSpaceBeforeSelectorSeparator(v)
	}
	if v, ok := cfg["space_after_selector_separator"].(string); ok {
		f.SetSpaceAfterSelectorSeparator(v)
	}
	if v, ok := cfg["space_around_selector_combinator"].(string); ok {
		f.SetSpaceAroundSelectorCombinator(v)
	}
	if v, ok := cfg["space_before_list_argument_separator"].(string); ok {
		f.SetSpaceBeforeListArgumentSeparator(v)
	}
	if m, ok := cfg["space_before_list_argument_separators"].(map[string]any); ok {
		sm := make(map[string]string, len(m))
		for k, v := range m {
			sm[k], _ = v.(string)
		}
		f.SetSpaceBeforeListArgumentSeparators(sm)
	}
	if v, ok := cfg["space_after_list_argument_separator"].(string); ok {
		f.SetSpaceAfterListArgumentSeparator(v)
	}
	if m, ok := cfg["space_after_list_argument_separators"].(map[string]any); ok {
		sm := make(map[string]string, len(m))
		for k, v := range m {
			sm[k], _ = v.(string)
		}
		f.SetSpaceAfterListArgumentSeparators(sm)
	}
	if v, ok := cfg["space_before_opening_brace"].(string); ok {
		f.SetSpaceBeforeOpeningBrace(v)
	}
	if v, ok := cfg["before_declaration_block"].(string); ok {
		f.SetBeforeDeclarationBlock(v)
	}
	if v, ok := cfg["after_declaration_block_selectors"].(string); ok {
		f.SetAfterDeclarationBlockSelectors(v)
	}
	if v, ok := cfg["after_declaration_block"].(string); ok {
		f.SetAfterDeclarationBlock(v)
	}
	if v, ok := cfg["indentation"].(string); ok {
		f.SetIndentation(v)
	}
	if v, ok := cfg["indent_with_tabs"].(float64); ok {
		f.IndentWithTabs(int(v))
	}
	if v, ok := cfg["indent_with_spaces"].(float64); ok {
		f.IndentWithSpaces(int(v))
	}
	if v, ok := cfg["ignore_exceptions"].(bool); ok {
		f.SetIgnoreExceptions(v)
	}
	if v, ok := cfg["be_lenient"].(bool); ok && v {
		f.BeLenient()
	}
	if v, ok := cfg["render_comments"].(bool); ok {
		f.SetRenderComments(v)
	}
	return f
}

func buildTestValue(spec map[string]any) cssparser.Value {
	typ, _ := spec["type"].(string)
	if typ == "" {
		typ = "String"
	}
	switch typ {
	case "String":
		v, _ := spec["value"].(string)
		return cssparser.RawValue(v)
	case "Size":
		num, _ := spec["size"].(float64)
		unit, _ := spec["unit"].(string)
		isColor, _ := spec["is_color_component"].(bool)
		return cssparser.NewSize(num, unit, isColor)
	case "CSSString":
		s, _ := spec["string"].(string)
		return cssparser.NewCSSString(s)
	case "URL":
		u, _ := spec["url"].(string)
		return cssparser.NewURL(cssparser.NewCSSString(u))
	case "Color":
		pairs, _ := spec["components"].([]any)
		keys := make([]string, 0, len(pairs))
		vals := make(map[string]cssparser.Value, len(pairs))
		for _, p := range pairs {
			pm := p.(map[string]any)
			k, _ := pm["key"].(string)
			keys = append(keys, k)
			vals[k] = buildTestValue(pm["value"].(map[string]any))
		}
		return cssparser.NewColor(keys, vals)
	case "CSSFunction":
		name, _ := spec["name"].(string)
		sep, _ := spec["separator"].(string)
		if sep == "" {
			sep = ","
		}
		comps, _ := spec["components"].([]any)
		args := make([]cssparser.Value, 0, len(comps))
		for _, c := range comps {
			args = append(args, buildTestValue(c.(map[string]any)))
		}
		return cssparser.NewCSSFunction(name, args, sep)
	case "RuleValueList":
		sep, _ := spec["separator"].(string)
		if sep == "" {
			sep = ","
		}
		rvl := cssparser.NewRuleValueList(sep)
		comps, _ := spec["components"].([]any)
		for _, c := range comps {
			rvl.AddComponent(buildTestValue(c.(map[string]any)))
		}
		return rvl
	default:
		panic("unknown value builder type: " + typ)
	}
}

func buildTestDeclaration(spec map[string]any) *cssparser.Declaration {
	prop, _ := spec["property"].(string)
	line := 0
	col := -1
	if v, ok := spec["line"].(float64); ok {
		line = int(v)
	}
	if v, ok := spec["column"].(float64); ok {
		col = int(v)
	}
	decl := cssparser.NewDeclaration(prop, line, col)
	if v, exists := spec["value"]; exists && v != nil {
		decl.SetValue(buildTestValue(v.(map[string]any)))
	}
	if imp, ok := spec["important"].(bool); ok {
		decl.SetIsImportant(imp)
	}
	if cms, ok := spec["comments"].([]any); ok {
		out := make([]*cssparser.Comment, 0, len(cms))
		for _, c := range cms {
			out = append(out, cssparser.NewComment(c.(string)))
		}
		decl.SetComments(out)
	}
	return decl
}

func buildTestListItem(spec map[string]any) (cssparser.ListItem, error) {
	typ, _ := spec["type"].(string)
	switch typ {
	case "Charset":
		cs, _ := spec["charset"].(string)
		return cssparser.NewCharset(cssparser.NewCSSString(cs)), nil
	case "Import":
		u, _ := spec["url"].(string)
		mq, _ := spec["media_query"].(string)
		return cssparser.NewImport(cssparser.NewURL(cssparser.NewCSSString(u)), mq), nil
	case "CSSNamespace":
		u, _ := spec["url"].(string)
		prefix, _ := spec["prefix"].(string)
		asStr, _ := spec["url_as_string"].(bool)
		var urlVal cssparser.Value
		if asStr {
			urlVal = cssparser.NewCSSString(u)
		} else {
			urlVal = cssparser.NewURL(cssparser.NewCSSString(u))
		}
		return cssparser.NewCSSNamespace(urlVal, prefix)
	case "AtRuleStatement":
		name, _ := spec["name"].(string)
		args, _ := spec["arguments"].(string)
		return cssparser.NewAtRuleStatement(name, args), nil
	case "DeclarationBlock":
		block := cssparser.NewDeclarationBlock()
		if rawSels, ok := spec["selectors"]; ok && rawSels != nil {
			if err := setTestSelectors(block, rawSels); err != nil {
				return nil, err
			}
		}
		if decls, ok := spec["declarations"].([]any); ok {
			for _, d := range decls {
				block.AddDeclaration(buildTestDeclaration(d.(map[string]any)))
			}
		}
		return block, nil
	default:
		panic("unknown list item builder type: " + typ)
	}
}

func setTestSelectors(block *cssparser.DeclarationBlock, raw any) error {
	switch s := raw.(type) {
	case string:
		return block.SetSelectorsFromString(s)
	case []any:
		sels := make([]*cssparser.Selector, 0, len(s))
		for _, item := range s {
			sel, err := cssparser.NewSelector(item.(string))
			if err != nil {
				return err
			}
			sels = append(sels, sel)
		}
		block.SetSelectors(sels)
		return nil
	default:
		panic("unsupported selectors type")
	}
}

func applyTestMutation(doc *cssparser.Document, action map[string]any) error {
	kind, _ := action["action"].(string)
	switch kind {
	case "append_item":
		item, err := buildTestListItem(action["item"].(map[string]any))
		if err != nil {
			return err
		}
		doc.Append(item)
	case "prepend_item":
		item, err := buildTestListItem(action["item"].(map[string]any))
		if err != nil {
			return err
		}
		doc.Prepend(item)
	case "insert_before_index":
		item, err := buildTestListItem(action["item"].(map[string]any))
		if err != nil {
			return err
		}
		idx := int(action["index"].(float64))
		doc.InsertBefore(item, doc.Contents()[idx])
	case "remove_index":
		idx := int(action["index"].(float64))
		doc.Remove(doc.Contents()[idx])
	case "replace_index":
		idx := int(action["index"].(float64))
		rawItems := action["items"].([]any)
		items := make([]cssparser.ListItem, 0, len(rawItems))
		for _, ri := range rawItems {
			it, err := buildTestListItem(ri.(map[string]any))
			if err != nil {
				return err
			}
			items = append(items, it)
		}
		doc.Replace(doc.Contents()[idx], items...)
	case "splice":
		offset := int(action["offset"].(float64))
		length := len(doc.Contents())
		if v, ok := action["length"].(float64); ok {
			length = int(v)
		}
		var repl []cssparser.ListItem
		if rawItems, ok := action["items"].([]any); ok {
			for _, ri := range rawItems {
				it, err := buildTestListItem(ri.(map[string]any))
				if err != nil {
					return err
				}
				repl = append(repl, it)
			}
		}
		doc.Splice(offset, length, repl...)
	case "remove_block_by_selector":
		removeAll, _ := action["remove_all"].(bool)
		switch s := action["selectors"].(type) {
		case string:
			return doc.RemoveDeclarationBlockBySelectorString(s, removeAll)
		case []any:
			sels := make([]*cssparser.Selector, 0, len(s))
			for _, item := range s {
				sel, err := cssparser.NewSelector(item.(string))
				if err != nil {
					return err
				}
				sels = append(sels, sel)
			}
			doc.RemoveDeclarationBlockBySelector(sels, removeAll)
		}
	case "set_selectors":
		idx := int(action["block_index"].(float64))
		return setTestSelectors(doc.AllDeclarationBlocks()[idx], action["selectors"])
	case "remove_selector":
		idx := int(action["block_index"].(float64))
		doc.AllDeclarationBlocks()[idx].RemoveSelector(action["selector"].(string))
	case "add_declaration":
		idx := int(action["block_index"].(float64))
		block := doc.AllDeclarationBlocks()[idx]
		decl := buildTestDeclaration(action["declaration"].(map[string]any))
		sibling := -1
		if sibIdx, ok := action["sibling_index"].(float64); ok {
			sibling = int(sibIdx)
		}
		if sibling >= 0 && sibling < len(block.Declarations()) {
			block.AddDeclaration(decl, block.Declarations()[sibling])
		} else {
			block.AddDeclaration(decl)
		}
	case "remove_declaration_index":
		bIdx := int(action["block_index"].(float64))
		dIdx := int(action["decl_index"].(float64))
		block := doc.AllDeclarationBlocks()[bIdx]
		block.RemoveDeclaration(block.Declarations()[dIdx])
	case "remove_matching_declarations":
		bIdx := int(action["block_index"].(float64))
		doc.AllDeclarationBlocks()[bIdx].RemoveMatchingDeclarations(action["pattern"].(string))
	case "remove_all_declarations":
		bIdx := int(action["block_index"].(float64))
		doc.AllDeclarationBlocks()[bIdx].RemoveAllDeclarations()
	case "set_declarations":
		bIdx := int(action["block_index"].(float64))
		rawDecls := action["declarations"].([]any)
		decls := make([]*cssparser.Declaration, 0, len(rawDecls))
		for _, rd := range rawDecls {
			decls = append(decls, buildTestDeclaration(rd.(map[string]any)))
		}
		doc.AllDeclarationBlocks()[bIdx].SetDeclarations(decls)
	case "mutate_declaration":
		bIdx := int(action["block_index"].(float64))
		dIdx := int(action["decl_index"].(float64))
		decls := doc.AllDeclarationBlocks()[bIdx].Declarations()
		if dIdx >= len(decls) {
			return nil
		}
		decl := decls[dIdx]
		if v, ok := action["property"].(string); ok {
			decl.SetPropertyName(v)
		}
		if v, exists := action["value"]; exists {
			if v == nil {
				decl.SetValue(nil)
			} else {
				decl.SetValue(buildTestValue(v.(map[string]any)))
			}
		}
		if v, exists := action["add_value"]; exists {
			values := []cssparser.Value{buildTestValue(v.(map[string]any))}
			if rawSeparator, exists := action["add_value_type"]; exists {
				// PHP casts the value to a string: null gives the empty separator.
				separator, _ := rawSeparator.(string)
				decl.AddValue(values, separator)
			} else {
				decl.AddValue(values)
			}
		}
		if v, ok := action["important"].(bool); ok {
			decl.SetIsImportant(v)
		}
		if cms, ok := action["comments"].([]any); ok {
			out := make([]*cssparser.Comment, 0, len(cms))
			for _, c := range cms {
				out = append(out, cssparser.NewComment(c.(string)))
			}
			decl.SetComments(out)
		}
	case "mutate_at_rule":
		idx := int(action["index"].(float64))
		if idx >= len(doc.Contents()) {
			return nil
		}
		item := doc.Contents()[idx]
		switch node := item.(type) {
		case *cssparser.Charset:
			if v, ok := action["charset"].(string); ok {
				node.SetCharset(v)
			}
		case *cssparser.Import:
			if v, ok := action["url"].(string); ok {
				node.SetLocation(cssparser.NewURL(cssparser.NewCSSString(v)))
			}
		case *cssparser.CSSNamespace:
			if v, ok := action["url"].(string); ok {
				if err := node.SetURL(cssparser.NewURL(cssparser.NewCSSString(v))); err != nil {
					return err
				}
			}
			if v, ok := action["prefix"].(string); ok {
				node.SetPrefix(v)
			}
		case *cssparser.KeyFrame:
			if v, ok := action["vendor_keyframe"].(string); ok {
				node.SetVendorKeyFrame(v)
			}
			if v, ok := action["animation_name"].(string); ok {
				node.SetAnimationName(v)
			}
		}
	case "mutate_first_size":
		for _, v := range doc.AllValues(nil, false) {
			if sz, ok := v.(*cssparser.Size); ok {
				// PHP casts the value: a number, or a string such as "1e999" (out of range is infinity).
				switch n := action["size"].(type) {
				case float64:
					sz.SetSize(n)
				case string:
					if parsed, err := strconv.ParseFloat(n, 64); err == nil || errors.Is(err, strconv.ErrRange) {
						sz.SetSize(parsed)
					}
				}
				if rawUnit, exists := action["unit"]; exists {
					// PHP casts the value to a string: null gives the empty unit.
					unit, _ := rawUnit.(string)
					sz.SetUnit(unit)
				}
				break
			}
		}
	case "mutate_first_color":
		for _, v := range doc.AllValues(nil, false) {
			if col, ok := v.(*cssparser.Color); ok {
				pairs := action["components"].([]any)
				keys := make([]string, 0, len(pairs))
				vals := make(map[string]cssparser.Value, len(pairs))
				for _, p := range pairs {
					pm := p.(map[string]any)
					k := pm["key"].(string)
					keys = append(keys, k)
					vals[k] = buildTestValue(pm["value"].(map[string]any))
				}
				col.SetColor(keys, vals)
				break
			}
		}
	case "mutate_decl_color":
		bIdx := int(action["block_index"].(float64))
		dIdx := int(action["decl_index"].(float64))
		val := doc.AllDeclarationBlocks()[bIdx].Declarations()[dIdx].Value()
		if col, ok := val.(*cssparser.Color); ok {
			pairs := action["components"].([]any)
			keys := make([]string, 0, len(pairs))
			vals := make(map[string]cssparser.Value, len(pairs))
			for _, p := range pairs {
				pm := p.(map[string]any)
				k := pm["key"].(string)
				keys = append(keys, k)
				vals[k] = buildTestValue(pm["value"].(map[string]any))
			}
			col.SetColor(keys, vals)
		}
	default:
		panic("unknown mutation action: " + kind)
	}
	return nil
}

// encodeGoFloat writes a number as the generator does: JSON has no infinity or NaN, and PHP
// prints them in upper case.
func encodeGoFloat(f float64) any {
	if math.IsNaN(f) {
		return "NAN"
	}
	if math.IsInf(f, 1) {
		return "INF"
	}
	if math.IsInf(f, -1) {
		return "-INF"
	}
	return f
}

func nullableLine(p cssparser.Positionable) any {
	if !p.HasLineNumber() {
		return nil
	}
	return float64(p.LineNumber())
}

func nullableColumn(p cssparser.Positionable) any {
	if !p.HasColumnNumber() {
		return nil
	}
	return float64(p.ColumnNumber())
}

func encodeGoComments(cms []*cssparser.Comment) []any {
	out := make([]any, 0, len(cms))
	for _, c := range cms {
		out = append(out, map[string]any{
			"type": "Comment",
			"line": nullableLine(c),
			"text": c.Comment(),
		})
	}
	return out
}

func encodeGoSelector(sel *cssparser.Selector) map[string]any {
	comps := make([]any, 0, len(sel.Components()))
	for _, c := range sel.Components() {
		switch v := c.(type) {
		case *cssparser.CompoundSelector:
			comps = append(comps, map[string]any{
				"type":        "CompoundSelector",
				"value":       v.Value(),
				"specificity": float64(v.Specificity()),
			})
		case *cssparser.Combinator:
			comps = append(comps, map[string]any{
				"type":  "Combinator",
				"value": v.Value(),
			})
		}
	}
	typ := "Selector"
	if sel.IsKeyframe() {
		typ = "KeyframeSelector"
	}
	return map[string]any{
		"type":        typ,
		"specificity": float64(sel.Specificity()),
		"components":  comps,
	}
}

func encodeGoValue(v cssparser.Value) any {
	if v == nil {
		return nil
	}
	switch val := v.(type) {
	case cssparser.RawValue:
		return map[string]any{
			"type":  "String",
			"value": string(val),
		}
	case *cssparser.Size:
		var unit any
		if val.HasUnit() {
			unit = val.Unit()
		}
		return map[string]any{
			"type":               "Size",
			"line":               nullableLine(val),
			"size":               encodeGoFloat(val.Size()),
			"unit":               unit,
			"is_color_component": val.IsColorComponent(),
			"is_size":            val.IsSize(),
			"is_relative":        val.IsRelative(),
		}
	case *cssparser.CSSString:
		return map[string]any{
			"type":   "CSSString",
			"line":   nullableLine(val),
			"string": val.String(),
		}
	case *cssparser.URL:
		return map[string]any{
			"type": "URL",
			"line": nullableLine(val),
			"url":  encodeGoValue(val.URL()),
		}
	case *cssparser.Color:
		order := val.ChannelOrder()
		colorMap := val.Color()
		comps := make([]any, 0, len(order))
		for _, k := range order {
			comps = append(comps, map[string]any{
				"key":   k,
				"value": encodeGoValue(colorMap[k]),
			})
		}
		return map[string]any{
			"type":       "Color",
			"line":       nullableLine(val),
			"mode":       val.ColorDescription(),
			"components": comps,
		}
	case *cssparser.CalcFunction:
		comps := make([]any, 0, len(val.Components()))
		for _, c := range val.Components() {
			comps = append(comps, encodeGoValue(c))
		}
		return map[string]any{
			"type":       "CalcFunction",
			"line":       nullableLine(val),
			"name":       val.Name(),
			"separator":  val.Separator(),
			"components": comps,
		}
	case *cssparser.CSSFunction:
		comps := make([]any, 0, len(val.Components()))
		for _, c := range val.Components() {
			comps = append(comps, encodeGoValue(c))
		}
		return map[string]any{
			"type":       "CSSFunction",
			"line":       nullableLine(val),
			"name":       val.Name(),
			"separator":  val.Separator(),
			"components": comps,
		}
	case *cssparser.LineName:
		comps := make([]any, 0, len(val.Components()))
		for _, c := range val.Components() {
			comps = append(comps, string(c.(cssparser.RawValue)))
		}
		return map[string]any{
			"type":       "LineName",
			"line":       nullableLine(val),
			"components": comps,
		}
	case *cssparser.CalcRuleValueList:
		comps := make([]any, 0, len(val.Components()))
		for _, c := range val.Components() {
			comps = append(comps, encodeGoValue(c))
		}
		return map[string]any{
			"type":       "CalcRuleValueList",
			"line":       nullableLine(val),
			"separator":  val.Separator(),
			"components": comps,
		}
	case *cssparser.RuleValueList:
		comps := make([]any, 0, len(val.Components()))
		for _, c := range val.Components() {
			comps = append(comps, encodeGoValue(c))
		}
		return map[string]any{
			"type":       "RuleValueList",
			"line":       nullableLine(val),
			"separator":  val.Separator(),
			"components": comps,
		}
	default:
		panic("unsupported value type")
	}
}

func encodeGoDeclaration(d *cssparser.Declaration) map[string]any {
	return map[string]any{
		"type":      "Declaration",
		"line":      nullableLine(d),
		"column":    nullableColumn(d),
		"comments":  encodeGoComments(d.Comments()),
		"property":  d.PropertyName(),
		"value":     encodeGoValue(d.Value()),
		"important": d.IsImportant(),
	}
}

func encodeGoListItem(item cssparser.ListItem) map[string]any {
	switch node := item.(type) {
	case *cssparser.Document:
		contents := make([]any, 0, len(node.Contents()))
		for _, c := range node.Contents() {
			contents = append(contents, encodeGoListItem(c))
		}
		return map[string]any{
			"type":     "Document",
			"line":     nullableLine(node),
			"comments": encodeGoComments(node.Comments()),
			"contents": contents,
		}
	case *cssparser.Charset:
		return map[string]any{
			"type":     "Charset",
			"line":     nullableLine(node),
			"comments": encodeGoComments(node.Comments()),
			"charset":  node.Charset(),
		}
	case *cssparser.Import:
		var mq any
		if node.HasMediaQuery() {
			mq = node.MediaQuery()
		}
		return map[string]any{
			"type":        "Import",
			"line":        nullableLine(node),
			"comments":    encodeGoComments(node.Comments()),
			"location":    encodeGoValue(node.Location()),
			"media_query": mq,
		}
	case *cssparser.CSSNamespace:
		var prefix any
		if node.HasPrefix() {
			prefix = node.Prefix()
		}
		return map[string]any{
			"type":     "CSSNamespace",
			"line":     nullableLine(node),
			"comments": encodeGoComments(node.Comments()),
			"prefix":   prefix,
			"url":      encodeGoValue(node.URL()),
		}
	case *cssparser.AtRuleStatement:
		return map[string]any{
			"type":      "AtRuleStatement",
			"line":      nullableLine(node),
			"comments":  encodeGoComments(node.Comments()),
			"name":      node.AtRuleName(),
			"arguments": node.AtRuleArgs(),
		}
	case *cssparser.AtRuleBlockList:
		contents := make([]any, 0, len(node.Contents()))
		for _, c := range node.Contents() {
			contents = append(contents, encodeGoListItem(c))
		}
		return map[string]any{
			"type":      "AtRuleBlockList",
			"line":      nullableLine(node),
			"comments":  encodeGoComments(node.Comments()),
			"name":      node.AtRuleName(),
			"arguments": node.AtRuleArgs(),
			"contents":  contents,
		}
	case *cssparser.KeyFrame:
		contents := make([]any, 0, len(node.Contents()))
		for _, c := range node.Contents() {
			contents = append(contents, encodeGoListItem(c))
		}
		return map[string]any{
			"type":            "KeyFrame",
			"line":            nullableLine(node),
			"comments":        encodeGoComments(node.Comments()),
			"vendor_keyframe": node.VendorKeyFrame(),
			"animation_name":  node.AnimationName(),
			"contents":        contents,
		}
	case *cssparser.AtRuleSet:
		decls := make([]any, 0, len(node.Declarations()))
		for _, d := range node.Declarations() {
			decls = append(decls, encodeGoDeclaration(d))
		}
		return map[string]any{
			"type":         "AtRuleSet",
			"line":         nullableLine(node),
			"comments":     encodeGoComments(node.Comments()),
			"name":         node.AtRuleName(),
			"arguments":    node.AtRuleArgs(),
			"declarations": decls,
		}
	case *cssparser.DeclarationBlock:
		sels := make([]any, 0, len(node.Selectors()))
		for _, s := range node.Selectors() {
			sels = append(sels, encodeGoSelector(s))
		}
		decls := make([]any, 0, len(node.Declarations()))
		for _, d := range node.Declarations() {
			decls = append(decls, encodeGoDeclaration(d))
		}
		return map[string]any{
			"type":         "DeclarationBlock",
			"line":         nullableLine(node),
			"comments":     encodeGoComments(node.Comments()),
			"selectors":    sels,
			"declarations": decls,
		}
	case *cssparser.RuleSet:
		decls := make([]any, 0, len(node.Declarations()))
		for _, d := range node.Declarations() {
			decls = append(decls, encodeGoDeclaration(d))
		}
		return map[string]any{
			"type":         "RuleSet",
			"line":         nullableLine(node),
			"comments":     encodeGoComments(node.Comments()),
			"declarations": decls,
		}
	default:
		panic("unsupported list item")
	}
}

func encodeGoError(err error) map[string]any {
	var se *cssparser.SourceError
	if errors.As(err, &se) {
		cls := "SourceException"
		switch se.Kind {
		case cssparser.ErrUnexpectedEOF:
			cls = "UnexpectedEOFException"
		case cssparser.ErrUnexpectedToken:
			cls = "UnexpectedTokenException"
		case cssparser.ErrOutput:
			cls = "OutputException"
		}
		var line any
		if se.Line > 0 {
			line = float64(se.Line)
		}
		return map[string]any{
			"ok":          false,
			"error_class": cls,
			"line":        line,
			"message":     se.Error(),
		}
	}
	cls := "RuntimeException"
	if errors.Is(err, cssparser.ErrInvalidValue) {
		cls = "UnexpectedValueException"
	}
	return map[string]any{
		"ok":          false,
		"error_class": cls,
		"line":        nil,
		"message":     err.Error(),
	}
}

func assertFixtureEqual(t *testing.T, want, got map[string]any) {
	t.Helper()
	wantOK, _ := want["ok"].(bool)
	gotOK, _ := got["ok"].(bool)
	if wantOK != gotOK {
		wb, _ := json.MarshalIndent(want, "", "  ")
		gb, _ := json.MarshalIndent(got, "", "  ")
		t.Fatalf("ok mismatch:\nwant:\n%s\ngot:\n%s", wb, gb)
	}
	if !wantOK {
		if want["error_class"] != got["error_class"] {
			t.Fatalf("error_class mismatch: want %v (msg=%v), got %v (msg=%v)", want["error_class"], want["message"], got["error_class"], got["message"])
		}
		if want["message"] != got["message"] {
			t.Fatalf("error message mismatch: want %q, got %q", want["message"], got["message"])
		}
		if !reflect.DeepEqual(want["line"], got["line"]) {
			t.Fatalf("error line mismatch: want %v, got %v (msg=%v)", want["line"], got["line"], got["message"])
		}
		if wv, ok := want["is_valid"]; ok {
			if !reflect.DeepEqual(wv, got["is_valid"]) {
				t.Fatalf("error is_valid mismatch: want %v, got %v", wv, got["is_valid"])
			}
		}
		return
	}
	// PHP writes an empty associative array as `[]`.
	if empty, ok := want["associative"].([]any); ok && len(empty) == 0 {
		if assoc, ok := got["associative"].(map[string]any); ok && len(assoc) == 0 {
			want = maps.Clone(want)
			want["associative"] = map[string]any{}
		}
	}
	if !deepEqualJSON(want, got) {
		wb, _ := json.MarshalIndent(want, "", "  ")
		gb, _ := json.MarshalIndent(got, "", "  ")
		t.Fatalf("fixture mismatch:\nwant:\n%s\ngot:\n%s", wb, gb)
	}
}

func deepEqualJSON(a, b any) bool {
	if a == nil && b == nil {
		return true
	}
	switch va := a.(type) {
	case float64:
		vb, ok := b.(float64)
		if !ok {
			return false
		}
		if math.IsNaN(va) && math.IsNaN(vb) {
			return true
		}
		return va == vb
	case map[string]any:
		vb, ok := b.(map[string]any)
		if !ok || len(va) != len(vb) {
			return false
		}
		for k, av := range va {
			bv, exists := vb[k]
			if !exists || !deepEqualJSON(av, bv) {
				return false
			}
		}
		return true
	case []any:
		vb, ok := b.([]any)
		if !ok || len(va) != len(vb) {
			return false
		}
		for i := range va {
			if !deepEqualJSON(va[i], vb[i]) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(a, b)
	}
}
