package main

import ("encoding/json"; "fmt"; "os")

const version = "1.0.0"
func printJSON(v any) { b, _ := json.MarshalIndent(v, "", "  "); fmt.Println(string(b)) }
func main() {
	args := []string{}
	for _, x := range os.Args[1:] { if x != "--lang" { args = append(args, x) } }
	// drop a bare lang value after --lang was removed
	filtered := []string{}; skip := false
	for i, x := range os.Args[1:] {
		if skip { skip = false; continue }
		if x == "--lang" { skip = true; _ = i; continue }
		filtered = append(filtered, x)
	}
	args = filtered
	cmd := "demo"; if len(args) > 0 { cmd = args[0] }
	switch cmd {
	case "--version", "version": fmt.Println("ara1868 " + version)
	case "demo": printJSON(demo())
	case "rank", "explore":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "usage: ara1868 rank exemplo/dados.json"); os.Exit(2) }
		raw, err := os.ReadFile(args[1]); if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		var in struct { Threshold float64 `json:"threshold"`; Kind string `json:"kind"`; Items []Item `json:"items"` }
		if err := json.Unmarshal(raw, &in); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		items := in.Items; if len(items) == 0 { items = dataset }
		printJSON(analyze(items, in.Threshold, in.Kind))
	case "grafico":
		svg := chartSVG(demo())
		if len(args) > 1 { if err := os.WriteFile(args[1], []byte(svg), 0644); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) } } else { fmt.Print(svg) }
	case "serve": serve()
	default: fmt.Fprintln(os.Stderr, "commands: demo | rank <file> | grafico [path] | serve | --version"); os.Exit(2)
	}
}
