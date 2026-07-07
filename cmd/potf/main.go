// Command potf ("primes of the form") determines which primes are
// represented by x² + n·y², implementing Algorithm 39 of the Quadratic Forms
// notes (https://math.berkeley.edu/~tb65536/QuadraticForms.pdf) on top of
// Conway's topograph.
//
// Usage:
//
//	potf [flags] n
//
// Output: a modulus m and residues d₁, ..., d_l such that every represented
// odd prime p ∤ Δ satisfies p mod m ∈ {d₁, ..., d_l} — an exact
// characterization when the genus map is injective, a necessary condition
// otherwise — plus the fate of the special primes (2 and p | Δ).
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"potf/qf"
)

func main() {
	maxClasses := flag.Int64("max-classes", 512, "cap on enumerated congruence classes (0 = unlimited)")
	quiet := flag.Bool("quiet", false, "print only the final result")
	noTopo := flag.Bool("no-topo", false, "skip topograph drawings")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: potf [flags] n\n\nClassifies the primes represented by x² + n·y² (n any nonzero integer;\nuse a negative n for x² − |n|·y²).\n\nflags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	n, err := strconv.ParseInt(flag.Arg(0), 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "potf: invalid n %q: %v\n", flag.Arg(0), err)
		os.Exit(2)
	}

	logf := func(format string, args ...any) {
		if !*quiet {
			fmt.Printf("  "+format+"\n", args...)
		}
	}

	if !*quiet {
		fmt.Printf("\n═══ primes of the form %s ═══\n\n", qf.Principal(n))
	}

	result, err := qf.Run(n, qf.Options{MaxClasses: *maxClasses, Log: logf})
	if err != nil {
		fmt.Fprintf(os.Stderr, "potf: %v\n", err)
		os.Exit(1)
	}

	if !*quiet {
		printClassification(result, !*noTopo)
	}
	printSummary(result, *quiet)
}

func printClassification(r *qf.Result, topo bool) {
	cl := r.Classification
	chars := cl.Chars

	fmt.Printf("\n─── the class group C(%d): %d class(es), %d genera ───\n",
		r.D, cl.H(), chars.NumGenera())
	fmt.Printf("\n  genus characters: %s   (μ = %d, conductor m = %d)\n",
		strings.Join(chars.Labels(), ", "), chars.Mu, chars.Modulus())

	for i, class := range cl.Classes {
		tags := []string{}
		if class.Principal {
			tags = append(tags, "principal — the class of "+r.Form.String())
		}
		if class.Ambiguous {
			tags = append(tags, "reflection-symmetric")
		} else {
			tags = append(tags, "NOT reflection-symmetric")
		}
		fmt.Printf("\n  class %d: %s   genus (%s)   [%s]\n",
			i+1, class.Rep, qf.SignatureString(class.Genus), strings.Join(tags, "; "))
		if topo {
			var drawing string
			if class.Well != nil {
				drawing = class.Well.Render()
			} else {
				drawing = class.Cycle.Render()
			}
			for _, line := range strings.Split(strings.TrimRight(drawing, "\n"), "\n") {
				fmt.Printf("    %s\n", line)
			}
		}
	}
	fmt.Println()
}

func printSummary(r *qf.Result, quiet bool) {
	fmt.Printf("─── result for p prime, p = %s ───\n\n", r.Form)

	// Special primes first.
	var yes, no []string
	for _, sp := range r.SpecialPrimes {
		if sp.Represented {
			yes = append(yes, fmt.Sprintf("%d = f%s", sp.P, sp.Witness))
		} else {
			no = append(no, fmt.Sprintf("%d", sp.P))
		}
	}
	if len(yes) > 0 {
		fmt.Printf("  special primes represented:     %s\n", strings.Join(yes, ", "))
	}
	if len(no) > 0 {
		fmt.Printf("  special primes NOT represented: %s\n", strings.Join(no, ", "))
	}

	fmt.Printf("\n  m = %d, l = %s\n", r.Modulus, r.Count)
	if r.Classes != nil {
		fmt.Printf("\n  p ≡ %s  (mod %d)\n", joinInts(r.Classes), r.Modulus)
	} else {
		fmt.Printf("\n  (%s classes — rerun with -max-classes 0 to enumerate)\n", r.Count)
	}

	if r.Exact {
		fmt.Printf("\n  EXACT: the genus map is injective (every topograph of discriminant %d\n", r.D)
		fmt.Printf("  is reflection-symmetric), so an odd prime p ∤ %d is represented by\n", r.D)
		fmt.Printf("  %s if and only if it lies in these congruence classes.\n", r.Form)
	} else {
		fmt.Printf("\n  NECESSARY ONLY: several classes share a genus, so these congruence\n")
		fmt.Printf("  classes are necessary but not sufficient — they select the genus of\n")
		fmt.Printf("  %s, and congruences cannot separate classes within a genus.\n", r.Form)
	}
}

func joinInts(xs []int64) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.FormatInt(x, 10)
	}
	return strings.Join(parts, ", ")
}
