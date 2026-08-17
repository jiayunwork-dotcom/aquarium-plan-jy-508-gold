package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"aquarium-plan/internal/compat"
	"aquarium-plan/internal/stock"
	"aquarium-plan/internal/tank"
)

func fail(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func reorderFlags(args []string) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && a != "-" && a != "--" {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

func parseDimensions(args []string) *tank.Tank {
	if len(args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: aquarium-plan <command> <length-cm> <width-cm> <height-cm> [plan.tsv]")
		os.Exit(2)
	}
	dims := make([]float64, 3)
	for i, a := range args[:3] {
		v, err := strconv.ParseFloat(a, 64)
		fail(err)
		dims[i] = v
	}
	tk, err := tank.NewTank(dims[0], dims[1], dims[2])
	fail(err)
	return tk
}

type planLine struct {
	stock.Planned
	Temperament compat.Temperament
}

func readPlan(path string) ([]planLine, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []planLine
	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		s := strings.TrimPrefix(sc.Text(), "\ufeff")
		s = strings.TrimSpace(s)
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		fields := strings.Fields(s)
		if len(fields) != 5 {
			return nil, fmt.Errorf("%s:%d: want \"count name adultCm temperament minGroup\", got %q", path, lineNo, s)
		}
		count, err := strconv.Atoi(fields[0])
		if err != nil || count < 1 {
			return nil, fmt.Errorf("%s:%d: bad count %q", path, lineNo, fields[0])
		}
		cm, err := strconv.ParseFloat(fields[2], 64)
		if err != nil || cm <= 0 {
			return nil, fmt.Errorf("%s:%d: bad adult size %q", path, lineNo, fields[2])
		}
		tem, err := compat.ParseTemperament(fields[3])
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, lineNo, err)
		}
		minGroup, err := strconv.Atoi(fields[4])
		if err != nil || minGroup < 1 {
			return nil, fmt.Errorf("%s:%d: bad min group %q", path, lineNo, fields[4])
		}
		out = append(out, planLine{
			Planned:     stock.Planned{Name: fields[1], AdultCm: cm, Count: count, MinGroup: minGroup},
			Temperament: tem,
		})
	}
	return out, sc.Err()
}

func cmdTank(args []string) {
	fs := flag.NewFlagSet("tank", flag.ExitOnError)
	fail(fs.Parse(args))
	tk := parseDimensions(fs.Args())
	usable, err := tk.UsableLiters(10)
	fail(err)
	fmt.Printf("full volume:     %.1f L\n", tk.VolumeLiters())
	fmt.Printf("usable (10 cm):  %.1f L\n", usable)
	fmt.Printf("filter flow:     %d L/h\n", tk.FilterFlowLPH())
	fmt.Printf("heater:          %d W\n", tk.HeaterWatts())
}

func cmdStock(args []string) {
	fs := flag.NewFlagSet("stock", flag.ExitOnError)
	fail(fs.Parse(args))
	rest := fs.Args()
	if len(rest) != 4 {
		fmt.Fprintln(os.Stderr, "usage: aquarium-plan stock <length> <width> <height> <plan.tsv>")
		os.Exit(2)
	}
	tk := parseDimensions(rest[:3])
	usable, err := tk.UsableLiters(10)
	fail(err)
	lines, err := readPlan(rest[3])
	fail(err)
	var plan []stock.Planned
	for _, l := range lines {
		plan = append(plan, l.Planned)
	}
	rep, err := stock.Evaluate(usable, plan)
	fail(err)
	for _, p := range plan {
		max, err := stock.MaxCount(usable, p)
		fail(err)
		fmt.Printf("%-18s count=%-3d max=%-3d needs=%.1f L/fish\n", p.Name, p.Count, max, p.LitersPerFish())
	}
	fmt.Printf("total fish: %d, used %.1f L of %.1f L\n", rep.TotalFish, rep.UsedLiters, usable)
	for _, n := range rep.Notes {
		fmt.Println("note:", n)
	}
}

func cmdCheck(args []string) {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	fail(fs.Parse(args))
	rest := fs.Args()
	if len(rest) != 4 {
		fmt.Fprintln(os.Stderr, "usage: aquarium-plan check <length> <width> <height> <plan.tsv>")
		os.Exit(2)
	}
	tk := parseDimensions(rest[:3])
	usable, err := tk.UsableLiters(10)
	fail(err)
	lines, err := readPlan(rest[3])
	fail(err)
	fmt.Printf("usable water: %.1f L\n", usable)
	var species []compat.Species
	for _, l := range lines {
		species = append(species, compat.Species{Planned: l.Planned, Temperament: l.Temperament})
	}
	checker, err := compat.NewChecker(nil)
	fail(err)
	warns, err := checker.Check(species)
	fail(err)
	if len(warns) == 0 {
		fmt.Println("no compatibility warnings")
		return
	}
	for _, w := range warns {
		fmt.Printf("%s + %s: %s\n", w.A, w.B, w.Message)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: aquarium-plan <command> <args>

commands:
  tank <L> <W> <H>            volumes, filter and heater sizing
  stock <L> <W> <H> plan.tsv  stocking capacity per species
  check <L> <W> <H> plan.tsv  compatibility warnings`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := reorderFlags(os.Args[2:])
	switch cmd {
	case "tank":
		cmdTank(args)
	case "stock":
		cmdStock(args)
	case "check":
		cmdCheck(args)
	case "help", "-h":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", cmd)
		usage()
		os.Exit(2)
	}
}
