package charges

// Status represents the lifecycle state of a charge.
type Status struct {
	slug string
}

// String returns the machine-readable status slug.
func (s Status) String() string { return s.slug }

var (
	// Pending means the charge has been initiated but not yet processed.
	Pending = Status{slug: "pending"}

	// Processing means the charge is being processed by the payment network.
	Processing = Status{slug: "processing"}

	// Settled means the funds have been captured and will be deposited.
	Settled = Status{slug: "settled"}

	// Declined means the issuer declined the charge.
	Declined = Status{slug: "declined"}

	// Voided means the charge was cancelled before settlement.
	Voided = Status{slug: "voided"}

	// Refunded means the charge was refunded after settlement.
	Refunded = Status{slug: "refunded"}
)

// ParseStatus converts a wire-format status string to a Status.
// Returns Pending for unrecognised values.
func ParseStatus(s string) Status {
	switch s {
	case "pending":
		return Pending
	case "processing":
		return Processing
	case "settled":
		return Settled
	case "declined":
		return Declined
	case "voided":
		return Voided
	case "refunded":
		return Refunded
	default:
		return Pending
	}
}
