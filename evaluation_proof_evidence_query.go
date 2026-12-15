package sigvard

// ProofEvidenceQuery is which part of a run's proof evidence Evaluation.ProofEvidence reads: nil fields are left to
// the platform.
type ProofEvidenceQuery struct {
	// Function is the function whose evidence is read.
	Function *string
	// Order is how the evidence is ordered.
	Order *string
	// Page is the page, counted from 0 (the first page when nil).
	Page *int
}
