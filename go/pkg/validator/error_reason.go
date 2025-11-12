package validator

type ReasonCode int

const (
	ReasonCodeUnknown ReasonCode = iota
	ReasonCodeInvalid
	ReasonCodeRequired
	ReasonCodeMin
	ReasonCodeMax
	ReasonCodeInvalidURL
	ReasonCodeConflict
	ReasonCodeUnchangeable
	ReasonCodeReadonly
	ReasonCodeNotFound
	ReasonCodeDuplicate
	ReasonCodeBeforeTime
	ReasonCodeAfterTime
	ReasonCodeAngleDifferentProgramsLength
	ReasonCodeProgramDifference
	ReasonCodeAssetNotFound
	ReasonCodeLoudnessMustBeNormalized
	ReasonCodeNotEqual
	ReasonCodeBeforeStartingAdLinkage
	ReasonCodeInvalidContract
	ReasonPlayoutAdapterLinkageQuotaExceeded
	ReasonPlayoutAdapterLinkageUnchangeable
	ReasonPlayoutAdapterLinkageUnknown
)

func (r ReasonCode) String() string { //nolint:gocyclo
	switch r {
	case ReasonCodeUnknown:
		return "unknown"
	case ReasonCodeInvalid:
		return "invalid"
	case ReasonCodeRequired:
		return "required"
	case ReasonCodeMin:
		return "min"
	case ReasonCodeMax:
		return "max"
	case ReasonCodeInvalidURL:
		return "invalid_url"
	case ReasonCodeConflict:
		return "conflict"
	case ReasonCodeUnchangeable:
		return "unchangeable"
	case ReasonCodeReadonly:
		return "readonly"
	case ReasonCodeNotFound:
		return "not_found"
	case ReasonCodeDuplicate:
		return "duplicate"
	case ReasonCodeBeforeTime:
		return "before_time"
	case ReasonCodeAfterTime:
		return "after_time"
	case ReasonCodeAngleDifferentProgramsLength:
		return "angle_different_programs_length"
	case ReasonCodeProgramDifference:
		return "program_difference"
	case ReasonCodeAssetNotFound:
		return "asset_not_found"
	case ReasonCodeLoudnessMustBeNormalized:
		return "loudness_must_be_normalized"
	case ReasonCodeNotEqual:
		return "not_equal"
	case ReasonCodeBeforeStartingAdLinkage:
		return "before_starting_ad_linkage"
	case ReasonCodeInvalidContract:
		return "invalid_contract"
	case ReasonPlayoutAdapterLinkageQuotaExceeded:
		return "playout_adapter_linkage_quota_exceeded"
	case ReasonPlayoutAdapterLinkageUnchangeable:
		return "playout_adapter_linkage_unchangeable"
	case ReasonPlayoutAdapterLinkageUnknown:
		return "playout_adapter_linkage_unknown"
	default:
		return "unknown"
	}
}
