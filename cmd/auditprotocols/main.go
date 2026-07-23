package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type protocolUse struct {
	Name        string
	ID          int
	SendCount   int
	ListenCount int
	Registered  bool
}

func main() {
	jsPath := flag.String("js", "", "path to Cocos bundled index*.js; defaults to newest static/assets/main/index*.js")
	mainPath := flag.String("main", "main.go", "path to Go file containing GWServer.AddRouter calls")
	protocolsPath := flag.String("protocols", "protocols/protocols.go", "path to Go protocol constants")
	top := flag.Int("top", 80, "maximum rows to print per section")
	failOnMissing := flag.Bool("fail-on-missing", false, "exit non-zero when frontend-sent protocols are not registered")
	flag.Parse()

	resolvedJS, err := resolveJS(*jsPath)
	must(err)

	jsBytes, err := os.ReadFile(resolvedJS)
	must(err)
	mainBytes, err := os.ReadFile(*mainPath)
	must(err)
	protocolBytes, err := os.ReadFile(*protocolsPath)
	must(err)

	frontendEnums := parseFrontendEnums(string(jsBytes))
	goConstants := parseGoConstants(string(protocolBytes))
	registered := parseRegisteredRouters(string(mainBytes))
	sent := parseCalls(string(jsBytes), ".Send(")
	listened := parseCalls(string(jsBytes), ".listenProtocol(")

	uses := map[string]*protocolUse{}
	ensure := func(name string) *protocolUse {
		if uses[name] == nil {
			id := frontendEnums[name]
			if id == 0 {
				id = goConstants[name]
			}
			uses[name] = &protocolUse{Name: name, ID: id}
		}
		return uses[name]
	}
	for name, count := range sent {
		ensure(name).SendCount = count
	}
	for name, count := range listened {
		ensure(name).ListenCount = count
	}
	for name := range registered {
		ensure(name).Registered = true
	}

	var missingSent, missingEnum, registeredOnly []*protocolUse
	for name, count := range sent {
		use := ensure(name)
		if frontendEnums[name] == 0 && goConstants[name] == 0 {
			missingEnum = append(missingEnum, use)
		}
		if count > 0 && !registered[name] {
			missingSent = append(missingSent, use)
		}
	}
	for name := range registered {
		if sent[name] == 0 && listened[name] == 0 {
			registeredOnly = append(registeredOnly, ensure(name))
		}
	}

	sortUses(missingSent)
	sortUses(missingEnum)
	sortUses(registeredOnly)

	fmt.Println("Protocol coverage audit")
	fmt.Println(strings.Repeat("=", 24))
	fmt.Printf("JS bundle:              %s\n", resolvedJS)
	fmt.Printf("Frontend enum entries:  %d\n", len(frontendEnums))
	fmt.Printf("Frontend Send protocols:%d\n", len(sent))
	fmt.Printf("Frontend listen entries:%d\n", len(listened))
	fmt.Printf("Backend routers:        %d\n", len(registered))
	fmt.Printf("Missing sent routers:   %d\n", len(missingSent))
	fmt.Println()

	printSection("Missing routers for protocols the frontend actively Send()s", missingSent, *top)
	printSection("Send() protocols not found in frontend enums or Go constants", missingEnum, *top)
	printSection("Registered routers not observed in frontend Send()/listenProtocol()", registeredOnly, *top)

	if *failOnMissing && len(missingSent) > 0 {
		os.Exit(2)
	}
}

func resolveJS(path string) (string, error) {
	if path != "" {
		return path, nil
	}
	matches, err := filepath.Glob("static/assets/main/index*.js")
	if err != nil {
		return "", err
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("no static/assets/main/index*.js found")
	}
	sort.Slice(matches, func(i, j int) bool {
		iInfo, iErr := os.Stat(matches[i])
		jInfo, jErr := os.Stat(matches[j])
		if iErr == nil && jErr == nil && !iInfo.ModTime().Equal(jInfo.ModTime()) {
			return iInfo.ModTime().After(jInfo.ModTime())
		}
		return matches[i] > matches[j]
	})
	return matches[0], nil
}

func parseFrontendEnums(js string) map[string]int {
	result := map[string]int{}
	// Minified TS enums look like: e[e.P_Role_TakeTask=2000072]="P_Role_TakeTask"
	re := regexp.MustCompile(`\[[A-Za-z_$][A-Za-z0-9_$]*\.((?:P|S|C|T)_[A-Za-z0-9_]+)=([0-9]+)\]="([^"]+)"`)
	for _, match := range re.FindAllStringSubmatch(js, -1) {
		name := match[1]
		if name != match[3] {
			continue
		}
		id, _ := strconv.Atoi(match[2])
		result[name] = id
	}
	return result
}

func parseGoConstants(src string) map[string]int {
	result := map[string]int{}
	re := regexp.MustCompile(`(?m)^\s*((?:P|S|C|T)_[A-Za-z0-9_]+)\s*=\s*([0-9]+)`)
	for _, match := range re.FindAllStringSubmatch(src, -1) {
		id, _ := strconv.Atoi(match[2])
		result[match[1]] = id
	}
	return result
}

func parseRegisteredRouters(src string) map[string]bool {
	result := map[string]bool{}
	re := regexp.MustCompile(`AddRouter\(\s*protocols\.((?:P|S|C|T)_[A-Za-z0-9_]+)`)
	for _, match := range re.FindAllStringSubmatch(src, -1) {
		result[match[1]] = true
	}
	return result
}

func parseCalls(js, marker string) map[string]int {
	result := map[string]int{}
	tokenRE := regexp.MustCompile(`(?:^|[^A-Za-z0-9_])((?:P)_[A-Za-z0-9_]+)`)
	for offset := 0; ; {
		idx := strings.Index(js[offset:], marker)
		if idx < 0 {
			break
		}
		start := offset + idx + len(marker)
		end := findCallEnd(js, start)
		if end <= start {
			offset = start
			continue
		}
		call := js[start:end]
		if comma := strings.Index(call, ","); comma >= 0 {
			call = call[:comma]
		}
		for _, match := range tokenRE.FindAllStringSubmatch(call, -1) {
			result[match[1]]++
		}
		offset = end
	}
	return result
}

func findCallEnd(src string, start int) int {
	depth := 1
	for i := start; i < len(src); i++ {
		switch src[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return len(src)
}

func sortUses(uses []*protocolUse) {
	sort.Slice(uses, func(i, j int) bool {
		if uses[i].SendCount != uses[j].SendCount {
			return uses[i].SendCount > uses[j].SendCount
		}
		if moduleOf(uses[i].Name) != moduleOf(uses[j].Name) {
			return moduleOf(uses[i].Name) < moduleOf(uses[j].Name)
		}
		return uses[i].Name < uses[j].Name
	})
}

func printSection(title string, rows []*protocolUse, top int) {
	fmt.Println(title)
	fmt.Println(strings.Repeat("-", len(title)))
	if len(rows) == 0 {
		fmt.Println("OK: none")
		fmt.Println()
		return
	}
	if top <= 0 || top > len(rows) {
		top = len(rows)
	}
	fmt.Printf("%-10s %-9s %-7s %-7s %s\n", "priority", "id", "send", "listen", "protocol")
	for i := 0; i < top; i++ {
		row := rows[i]
		fmt.Printf("%-10s %-9s %-7d %-7d %s\n",
			priority(row),
			idText(row.ID),
			row.SendCount,
			row.ListenCount,
			row.Name,
		)
	}
	if len(rows) > top {
		fmt.Printf("... %d more\n", len(rows)-top)
	}
	fmt.Println()
}

func priority(use *protocolUse) string {
	if use.SendCount >= 5 {
		return "P0"
	}
	if use.SendCount >= 2 {
		return "P1"
	}
	switch moduleOf(use.Name) {
	case "Login", "Role", "Recharge", "Match", "Fight":
		return "P1"
	case "Activity":
		return "P2"
	default:
		return "P3"
	}
}

func moduleOf(name string) string {
	trimmed := strings.TrimPrefix(name, "P_")
	if idx := strings.Index(trimmed, "_"); idx >= 0 {
		return trimmed[:idx]
	}
	return trimmed
}

func idText(id int) string {
	if id == 0 {
		return "-"
	}
	return strconv.Itoa(id)
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
