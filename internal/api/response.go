package api

import (
	"fmt"
	"strconv"

	"potf/qf"
)

const APIVersion = "v1"

type FormResponse struct {
	A       int64  `json:"a"`
	H       int64  `json:"h"`
	B       int64  `json:"b"`
	Display string `json:"display"`
}

type VectorResponse struct {
	X string `json:"x"`
	Y string `json:"y"`
}

type SpecialPrimeResponse struct {
	Prime       int64           `json:"prime"`
	Represented bool            `json:"represented"`
	Witness     *VectorResponse `json:"witness,omitempty"`
}

type ConstraintResponse struct {
	Character string  `json:"character"`
	Modulus   int64   `json:"modulus"`
	Residues  []int64 `json:"residues"`
}

type CongruenceResponse struct {
	Status           qf.ResultStatus      `json:"status"`
	Modulus          int64                `json:"modulus,omitempty"`
	Residues         []int64              `json:"residues,omitempty"`
	Count            string               `json:"count,omitempty"`
	Enumerated       bool                 `json:"enumerated"`
	EnumerationCap   int64                `json:"enumerationCap"`
	TargetSignature  []int                `json:"targetSignature,omitempty"`
	CharacterLabels  []string             `json:"characterLabels,omitempty"`
	LocalConstraints []ConstraintResponse `json:"localConstraints,omitempty"`
	Reason           string               `json:"reason"`
}

type CharacterSystemResponse struct {
	Mu          int      `json:"mu"`
	NumGenera   int      `json:"numGenera"`
	Conductor   int64    `json:"conductor"`
	Labels      []string `json:"labels"`
	OddPrimes   []int64  `json:"oddPrimes"`
	TwoAdicKind string   `json:"twoAdicKind"`
}

type WellResponse struct {
	Double bool     `json:"double"`
	Triple [3]int64 `json:"triple"`
}

type RiverResponse struct {
	Period   int          `json:"period"`
	Segments []qf.Segment `json:"segments"`
}

type ClassResponse struct {
	Index          int                `json:"index"`
	Representative FormResponse       `json:"representative"`
	Principal      bool               `json:"principal"`
	Ambiguous      bool               `json:"ambiguous"`
	Genus          []int              `json:"genus"`
	GenusDisplay   string             `json:"genusDisplay"`
	Well           *WellResponse      `json:"well,omitempty"`
	River          *RiverResponse     `json:"river,omitempty"`
	Graph          *qf.TopographGraph `json:"graph"`
}

type AnalyzeResponse struct {
	APIVersion      string                   `json:"apiVersion"`
	Input           int64                    `json:"input"`
	Form            FormResponse             `json:"form"`
	Discriminant    int64                    `json:"discriminant"`
	TopologyKind    string                   `json:"topologyKind"`
	Steps           []qf.StructuredStep      `json:"steps"`
	Classes         []ClassResponse          `json:"classes"`
	CharacterSystem *CharacterSystemResponse `json:"characterSystem,omitempty"`
	SpecialPrimes   []SpecialPrimeResponse   `json:"specialPrimes,omitempty"`
	Congruence      CongruenceResponse       `json:"congruence"`
	Lake            *qf.LakeAnalysis         `json:"lake,omitempty"`
	LakeGraph       *qf.TopographGraph       `json:"lakeGraph,omitempty"`
}

func buildAnalyzeResponse(n, maxClasses int64, graphDepth int) (*AnalyzeResponse, error) {
	analysis, err := qf.AnalyzeDetailed(n, qf.Options{MaxClasses: maxClasses})
	if err != nil {
		return nil, err
	}
	response := &AnalyzeResponse{
		APIVersion:   APIVersion,
		Input:        n,
		Form:         formResponse(analysis.Form),
		Discriminant: analysis.D,
		TopologyKind: analysis.TopologyKind,
		Steps:        analysis.Steps,
		Congruence:   congruenceResponse(analysis.Congruence),
		Lake:         analysis.Lake,
		Classes:      []ClassResponse{},
	}
	if analysis.Lake != nil {
		response.LakeGraph, err = qf.BuildTopographGraph(analysis.Form, "lake", graphDepth)
		return response, err
	}

	classification := analysis.Result.Classification
	response.CharacterSystem = &CharacterSystemResponse{
		Mu: classification.Chars.Mu, NumGenera: classification.Chars.NumGenera(),
		Conductor: classification.Chars.Modulus(), Labels: classification.Chars.Labels(),
		OddPrimes: classification.Chars.OddPrimes, TwoAdicKind: twoAdicName(classification.Chars.Two),
	}
	for _, special := range analysis.Result.SpecialPrimes {
		item := SpecialPrimeResponse{Prime: special.P, Represented: special.Represented}
		if special.Represented {
			item.Witness = &VectorResponse{X: special.Witness.X.String(), Y: special.Witness.Y.String()}
		}
		response.SpecialPrimes = append(response.SpecialPrimes, item)
	}
	for i, class := range classification.Classes {
		kind := "well"
		if class.Cycle != nil {
			kind = "river"
		}
		graph, graphErr := qf.BuildTopographGraph(class.Rep, kind, graphDepth)
		if graphErr != nil {
			return nil, fmt.Errorf("building graph for class %d: %w", i+1, graphErr)
		}
		item := ClassResponse{
			Index: i + 1, Representative: formResponse(class.Rep),
			Principal: class.Principal, Ambiguous: class.Ambiguous,
			Genus: class.Genus, GenusDisplay: qf.SignatureString(class.Genus), Graph: graph,
		}
		if class.Well != nil {
			item.Well = &WellResponse{Double: class.Well.Double, Triple: class.Well.Triple}
		} else {
			item.River = &RiverResponse{Period: len(class.Cycle.Segments), Segments: class.Cycle.Segments}
		}
		response.Classes = append(response.Classes, item)
	}
	return response, nil
}

func formResponse(f qf.Form) FormResponse {
	return FormResponse{A: f.A, H: f.H, B: f.B, Display: f.String()}
}

func congruenceResponse(c qf.CongruenceDetail) CongruenceResponse {
	out := CongruenceResponse{
		Status: c.Status, Modulus: c.Modulus, Residues: c.Residues, Count: c.Count,
		Enumerated: c.Enumerated, EnumerationCap: c.EnumerationCap,
		TargetSignature: c.TargetSignature, CharacterLabels: c.CharacterLabels, Reason: c.Reason,
	}
	for i, constraint := range c.LocalConstraints {
		label := "local_" + strconv.Itoa(i+1)
		if i < len(c.CharacterLabels) {
			label = c.CharacterLabels[i]
		}
		out.LocalConstraints = append(out.LocalConstraints, ConstraintResponse{
			Character: label, Modulus: constraint.M, Residues: constraint.Residues,
		})
	}
	return out
}

func twoAdicName(kind qf.TwoAdicKind) string {
	switch kind {
	case qf.TwoNone:
		return "none"
	case qf.TwoChiMinus1:
		return "chi_minus_1"
	case qf.TwoChi2:
		return "chi_2"
	case qf.TwoChiMinus2:
		return "chi_minus_2"
	default:
		return "chi_minus_1_and_chi_2"
	}
}
