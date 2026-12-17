package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	args := os.Args[1:]
	lang := "en"
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			lang = args[i+1]
		}
	}
	cmd := "demo"
	for _, a := range args {
		if len(a) > 0 && a[0] != '-' && a != lang {
			cmd = a
			break
		}
	}
	for _, a := range args {
		if a == "--version" {
			fmt.Println("ara1240 1.0.0")
			return
		}
	}
	switch cmd {
	case "version":
		fmt.Println("ara1240 1.0.0")
	case "demo":
		fmt.Println(DemoText(lang))
	case "grafico":
		out := "assets/grafico.svg"
		for i, a := range args {
			if a == "grafico" && i+1 < len(args) {
				out = args[i+1]
			}
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		fmt.Println("ARA 1240 Purchasing Manager at http://127.0.0.1:12400")
		if err := http.ListenAndServe("127.0.0.1:12400", handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "review":
		path := ""
		jsonOut := false
		for i, a := range args {
			if a == "review" && i+1 < len(args) {
				path = args[i+1]
			}
			if a == "--json" {
				jsonOut = true
			}
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "usage: ara1240 review exemplo/requests.json [--json]")
			os.Exit(2)
		}
		var in Input
		if err := json.Unmarshal(raw, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := Review(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if jsonOut {
			data, _ := json.MarshalIndent(res, "", "  ")
			fmt.Println(string(data))
		} else {
			fmt.Printf("Requests: %d · Total spend: $%.0f · Savings: $%.0f · Budget used: %.2f%%\n",
				res.Summary.Requests, res.Summary.TotalSpend, res.Summary.TotalSavings, res.Summary.BudgetUsePct)
			for _, i := range res.Items {
				fmt.Printf("  %-22s total $%.0f  %s  risk %s\n", i.Item, i.Total, i.Approval, i.Risk)
			}
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | review <file.json> [--json] | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
