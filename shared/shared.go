// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package shared

import (
	"encoding/json"
	"time"

	"github.com/Metronome-Industries/metronome-go/v3/internal/apijson"
	"github.com/Metronome-Industries/metronome-go/v3/packages/param"
	"github.com/Metronome-Industries/metronome-go/v3/packages/respjson"
)

// aliased to make [param.APIUnion] private when embedding
type paramUnion = param.APIUnion

// aliased to make [param.APIObject] private when embedding
type paramObj = param.APIObject

type BalanceFilterParam struct {
	// The balance type to filter by.
	//
	// Any of "PREPAID_COMMIT", "POSTPAID_COMMIT", "CREDIT".
	BalanceTypes []string `json:"balance_types,omitzero"`
	// Custom fields to compute balance across. Must match all custom fields
	CustomFields map[string]string `json:"custom_fields,omitzero"`
	// Specific IDs to compute balance across.
	IDs []string `json:"ids,omitzero" format:"uuid"`
	paramObj
}

func (r BalanceFilterParam) MarshalJSON() (data []byte, err error) {
	type shadow BalanceFilterParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BalanceFilterParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BaseThresholdCommit struct {
	// The commit product that will be used to generate the line item for commit
	// payment.
	ProductID   string `json:"product_id" api:"required"`
	Description string `json:"description"`
	// Specify the name of the line item for the threshold charge. If left blank, it
	// will default to the commit product name.
	Name string `json:"name"`
	// The priority of the commit, used to determine drawdown order. Lower priority
	// commits are consumed first. Defaults to 100 if not specified.
	Priority float64 `json:"priority"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ProductID   respjson.Field
		Description respjson.Field
		Name        respjson.Field
		Priority    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BaseThresholdCommit) RawJSON() string { return r.JSON.raw }
func (r *BaseThresholdCommit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BaseThresholdCommit to a BaseThresholdCommitParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BaseThresholdCommitParam.Overrides()
func (r BaseThresholdCommit) ToParam() BaseThresholdCommitParam {
	return param.Override[BaseThresholdCommitParam](json.RawMessage(r.RawJSON()))
}

// The property ProductID is required.
type BaseThresholdCommitParam struct {
	// The commit product that will be used to generate the line item for commit
	// payment.
	ProductID   string            `json:"product_id" api:"required"`
	Description param.Opt[string] `json:"description,omitzero"`
	// Specify the name of the line item for the threshold charge. If left blank, it
	// will default to the commit product name.
	Name param.Opt[string] `json:"name,omitzero"`
	// The priority of the commit, used to determine drawdown order. Lower priority
	// commits are consumed first. Defaults to 100 if not specified.
	Priority param.Opt[float64] `json:"priority,omitzero"`
	paramObj
}

func (r BaseThresholdCommitParam) MarshalJSON() (data []byte, err error) {
	type shadow BaseThresholdCommitParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BaseThresholdCommitParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BaseUsageFilter struct {
	GroupKey    string    `json:"group_key" api:"required"`
	GroupValues []string  `json:"group_values" api:"required"`
	StartingAt  time.Time `json:"starting_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		GroupKey    respjson.Field
		GroupValues respjson.Field
		StartingAt  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BaseUsageFilter) RawJSON() string { return r.JSON.raw }
func (r *BaseUsageFilter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BaseUsageFilter to a BaseUsageFilterParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BaseUsageFilterParam.Overrides()
func (r BaseUsageFilter) ToParam() BaseUsageFilterParam {
	return param.Override[BaseUsageFilterParam](json.RawMessage(r.RawJSON()))
}

// The properties GroupKey, GroupValues are required.
type BaseUsageFilterParam struct {
	GroupKey    string               `json:"group_key" api:"required"`
	GroupValues []string             `json:"group_values,omitzero" api:"required"`
	StartingAt  param.Opt[time.Time] `json:"starting_at,omitzero" format:"date-time"`
	paramObj
}

func (r BaseUsageFilterParam) MarshalJSON() (data []byte, err error) {
	type shadow BaseUsageFilterParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BaseUsageFilterParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Commit struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// Timestamp of when the commit was created.
	//
	//   - Recurring commits: latter of commit service period date and parent commit
	//     start date
	//   - Rollover commits: when the new contract started
	CreatedAt time.Time     `json:"created_at" api:"required" format:"date-time"`
	Product   CommitProduct `json:"product" api:"required"`
	// Any of "PREPAID", "POSTPAID".
	Type CommitType `json:"type" api:"required"`
	// The schedule that the customer will gain access to the credits purposed with
	// this commit.
	AccessSchedule ScheduleDuration `json:"access_schedule"`
	// (DEPRECATED) Use access_schedule + invoice_schedule instead.
	Amount                float64  `json:"amount"`
	ApplicableContractIDs []string `json:"applicable_contract_ids" format:"uuid"`
	ApplicableProductIDs  []string `json:"applicable_product_ids" format:"uuid"`
	ApplicableProductTags []string `json:"applicable_product_tags"`
	// RFC 3339 timestamp indicating when the commit was archived. If not provided, the
	// commit is not archived.
	ArchivedAt time.Time `json:"archived_at" format:"date-time"`
	// The current balance of the credit or commit. This balance reflects the amount of
	// credit or commit that the customer has access to use at this moment - thus,
	// expired and upcoming credit or commit segments contribute 0 to the balance. The
	// balance will match the sum of all ledger entries with the exception of the case
	// where the sum of negative manual ledger entries exceeds the positive amount
	// remaining on the credit or commit - in that case, the balance will be 0. All
	// manual ledger entries associated with active credit or commit segments are
	// included in the balance, including future-dated manual ledger entries.
	Balance  float64        `json:"balance"`
	Contract CommitContract `json:"contract"`
	// The ratio of the amount paid for the commit to the amount of credit granted.
	CostBasis float64 `json:"cost_basis"`
	// The actor who created this commit. Omitted for system-generated commits such as
	// recurring commits, rollover commits, and threshold commits.
	CreatedBy string `json:"created_by"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields map[string]string `json:"custom_fields"`
	Description  string            `json:"description"`
	// Optional configuration for commit hierarchy access control
	HierarchyConfiguration CommitHierarchyConfiguration `json:"hierarchy_configuration"`
	// The contract that this commit will be billed on.
	InvoiceContract CommitInvoiceContract `json:"invoice_contract"`
	// The schedule that the customer will be invoiced for this commit.
	InvoiceSchedule SchedulePointInTime `json:"invoice_schedule"`
	// A list of ordered events that impact the balance of a commit. For example, an
	// invoice deduction or a rollover.
	Ledger []CommitLedgerUnion `json:"ledger"`
	Name   string              `json:"name"`
	// This field's availability is dependent on your client's configuration.
	NetsuiteSalesOrderID string `json:"netsuite_sales_order_id"`
	// If multiple credits or commits are applicable, the one with the lower priority
	// will apply first.
	Priority float64 `json:"priority"`
	// Any of "COMMIT_RATE", "LIST_RATE".
	RateType CommitRateType `json:"rate_type"`
	// The ID of the recurring commit that this commit was generated from, if
	// applicable.
	RecurringCommitID string               `json:"recurring_commit_id" format:"uuid"`
	RolledOverFrom    CommitRolledOverFrom `json:"rolled_over_from"`
	RolloverFraction  float64              `json:"rollover_fraction"`
	// This field's availability is dependent on your client's configuration.
	SalesforceOpportunityID string `json:"salesforce_opportunity_id"`
	// List of filters that determine what kind of customer usage draws down a commit
	// or credit. A customer's usage needs to meet the condition of at least one of the
	// specifiers to contribute to a commit's or credit's drawdown.
	Specifiers []CommitSpecifier `json:"specifiers"`
	// Optional attributes controlling how this commit interacts with spend trackers.
	SpendTrackerAttributes CommitSpendTrackerAttributes `json:"spend_tracker_attributes"`
	// The subscription configuration for this commit, if it was generated from a
	// recurring commit with a subscription attached.
	SubscriptionConfig CommitSubscriptionConfig `json:"subscription_config"`
	// Prevents the creation of duplicates. If a request to create a commit or credit
	// is made with a uniqueness key that was previously used to create a commit or
	// credit, a new record will not be created and the request will fail with a 409
	// error.
	UniquenessKey string `json:"uniqueness_key"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		CreatedAt               respjson.Field
		Product                 respjson.Field
		Type                    respjson.Field
		AccessSchedule          respjson.Field
		Amount                  respjson.Field
		ApplicableContractIDs   respjson.Field
		ApplicableProductIDs    respjson.Field
		ApplicableProductTags   respjson.Field
		ArchivedAt              respjson.Field
		Balance                 respjson.Field
		Contract                respjson.Field
		CostBasis               respjson.Field
		CreatedBy               respjson.Field
		CustomFields            respjson.Field
		Description             respjson.Field
		HierarchyConfiguration  respjson.Field
		InvoiceContract         respjson.Field
		InvoiceSchedule         respjson.Field
		Ledger                  respjson.Field
		Name                    respjson.Field
		NetsuiteSalesOrderID    respjson.Field
		Priority                respjson.Field
		RateType                respjson.Field
		RecurringCommitID       respjson.Field
		RolledOverFrom          respjson.Field
		RolloverFraction        respjson.Field
		SalesforceOpportunityID respjson.Field
		Specifiers              respjson.Field
		SpendTrackerAttributes  respjson.Field
		SubscriptionConfig      respjson.Field
		UniquenessKey           respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Commit) RawJSON() string { return r.JSON.raw }
func (r *Commit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitProduct struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitProduct) RawJSON() string { return r.JSON.raw }
func (r *CommitProduct) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitType string

const (
	CommitTypePrepaid  CommitType = "PREPAID"
	CommitTypePostpaid CommitType = "POSTPAID"
)

type CommitContract struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitContract) RawJSON() string { return r.JSON.raw }
func (r *CommitContract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The contract that this commit will be billed on.
type CommitInvoiceContract struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitInvoiceContract) RawJSON() string { return r.JSON.raw }
func (r *CommitInvoiceContract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CommitLedgerUnion contains all possible properties and values from
// [CommitLedgerPrepaidCommitSegmentStartLedgerEntry],
// [CommitLedgerPrepaidCommitAutomatedInvoiceDeductionLedgerEntry],
// [CommitLedgerPrepaidCommitRolloverLedgerEntry],
// [CommitLedgerPrepaidCommitExpirationLedgerEntry],
// [CommitLedgerPrepaidCommitCanceledLedgerEntry],
// [CommitLedgerPrepaidCommitCreditedLedgerEntry],
// [CommitLedgerPrepaidCommitSeatBasedAdjustmentLedgerEntry],
// [CommitLedgerPostpaidCommitInitialBalanceLedgerEntry],
// [CommitLedgerPostpaidCommitAutomatedInvoiceDeductionLedgerEntry],
// [CommitLedgerPostpaidCommitRolloverLedgerEntry],
// [CommitLedgerPostpaidCommitTrueupLedgerEntry],
// [CommitLedgerPrepaidCommitManualLedgerEntry],
// [CommitLedgerPostpaidCommitManualLedgerEntry],
// [CommitLedgerPostpaidCommitExpirationLedgerEntry].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type CommitLedgerUnion struct {
	Amount        float64   `json:"amount"`
	SegmentID     string    `json:"segment_id"`
	Timestamp     time.Time `json:"timestamp"`
	Type          string    `json:"type"`
	InvoiceID     string    `json:"invoice_id"`
	ContractID    string    `json:"contract_id"`
	NewContractID string    `json:"new_contract_id"`
	Reason        string    `json:"reason"`
	JSON          struct {
		Amount        respjson.Field
		SegmentID     respjson.Field
		Timestamp     respjson.Field
		Type          respjson.Field
		InvoiceID     respjson.Field
		ContractID    respjson.Field
		NewContractID respjson.Field
		Reason        respjson.Field
		raw           string
	} `json:"-"`
}

func (u CommitLedgerUnion) AsCommitLedgerPrepaidCommitSegmentStartLedgerEntry() (v CommitLedgerPrepaidCommitSegmentStartLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitLedgerUnion) AsCommitLedgerPrepaidCommitAutomatedInvoiceDeductionLedgerEntry() (v CommitLedgerPrepaidCommitAutomatedInvoiceDeductionLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitLedgerUnion) AsCommitLedgerPrepaidCommitRolloverLedgerEntry() (v CommitLedgerPrepaidCommitRolloverLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitLedgerUnion) AsCommitLedgerPrepaidCommitExpirationLedgerEntry() (v CommitLedgerPrepaidCommitExpirationLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitLedgerUnion) AsCommitLedgerPrepaidCommitCanceledLedgerEntry() (v CommitLedgerPrepaidCommitCanceledLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitLedgerUnion) AsCommitLedgerPrepaidCommitCreditedLedgerEntry() (v CommitLedgerPrepaidCommitCreditedLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitLedgerUnion) AsCommitLedgerPrepaidCommitSeatBasedAdjustmentLedgerEntry() (v CommitLedgerPrepaidCommitSeatBasedAdjustmentLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitLedgerUnion) AsCommitLedgerPostpaidCommitInitialBalanceLedgerEntry() (v CommitLedgerPostpaidCommitInitialBalanceLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitLedgerUnion) AsCommitLedgerPostpaidCommitAutomatedInvoiceDeductionLedgerEntry() (v CommitLedgerPostpaidCommitAutomatedInvoiceDeductionLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitLedgerUnion) AsCommitLedgerPostpaidCommitRolloverLedgerEntry() (v CommitLedgerPostpaidCommitRolloverLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitLedgerUnion) AsCommitLedgerPostpaidCommitTrueupLedgerEntry() (v CommitLedgerPostpaidCommitTrueupLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitLedgerUnion) AsCommitLedgerPrepaidCommitManualLedgerEntry() (v CommitLedgerPrepaidCommitManualLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitLedgerUnion) AsCommitLedgerPostpaidCommitManualLedgerEntry() (v CommitLedgerPostpaidCommitManualLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitLedgerUnion) AsCommitLedgerPostpaidCommitExpirationLedgerEntry() (v CommitLedgerPostpaidCommitExpirationLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CommitLedgerUnion) RawJSON() string { return u.JSON.raw }

func (r *CommitLedgerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitLedgerPrepaidCommitSegmentStartLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_SEGMENT_START".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitLedgerPrepaidCommitSegmentStartLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CommitLedgerPrepaidCommitSegmentStartLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitLedgerPrepaidCommitAutomatedInvoiceDeductionLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_AUTOMATED_INVOICE_DEDUCTION".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitLedgerPrepaidCommitAutomatedInvoiceDeductionLedgerEntry) RawJSON() string {
	return r.JSON.raw
}
func (r *CommitLedgerPrepaidCommitAutomatedInvoiceDeductionLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitLedgerPrepaidCommitRolloverLedgerEntry struct {
	Amount        float64   `json:"amount" api:"required"`
	NewContractID string    `json:"new_contract_id" api:"required" format:"uuid"`
	SegmentID     string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp     time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_ROLLOVER".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount        respjson.Field
		NewContractID respjson.Field
		SegmentID     respjson.Field
		Timestamp     respjson.Field
		Type          respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitLedgerPrepaidCommitRolloverLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CommitLedgerPrepaidCommitRolloverLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitLedgerPrepaidCommitExpirationLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_EXPIRATION".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitLedgerPrepaidCommitExpirationLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CommitLedgerPrepaidCommitExpirationLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitLedgerPrepaidCommitCanceledLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_CANCELED".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitLedgerPrepaidCommitCanceledLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CommitLedgerPrepaidCommitCanceledLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitLedgerPrepaidCommitCreditedLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_CREDITED".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitLedgerPrepaidCommitCreditedLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CommitLedgerPrepaidCommitCreditedLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitLedgerPrepaidCommitSeatBasedAdjustmentLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_SEAT_BASED_ADJUSTMENT".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitLedgerPrepaidCommitSeatBasedAdjustmentLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CommitLedgerPrepaidCommitSeatBasedAdjustmentLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitLedgerPostpaidCommitInitialBalanceLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "POSTPAID_COMMIT_INITIAL_BALANCE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitLedgerPostpaidCommitInitialBalanceLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CommitLedgerPostpaidCommitInitialBalanceLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitLedgerPostpaidCommitAutomatedInvoiceDeductionLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "POSTPAID_COMMIT_AUTOMATED_INVOICE_DEDUCTION".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitLedgerPostpaidCommitAutomatedInvoiceDeductionLedgerEntry) RawJSON() string {
	return r.JSON.raw
}
func (r *CommitLedgerPostpaidCommitAutomatedInvoiceDeductionLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitLedgerPostpaidCommitRolloverLedgerEntry struct {
	Amount        float64   `json:"amount" api:"required"`
	NewContractID string    `json:"new_contract_id" api:"required" format:"uuid"`
	SegmentID     string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp     time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "POSTPAID_COMMIT_ROLLOVER".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount        respjson.Field
		NewContractID respjson.Field
		SegmentID     respjson.Field
		Timestamp     respjson.Field
		Type          respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitLedgerPostpaidCommitRolloverLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CommitLedgerPostpaidCommitRolloverLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitLedgerPostpaidCommitTrueupLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "POSTPAID_COMMIT_TRUEUP".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitLedgerPostpaidCommitTrueupLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CommitLedgerPostpaidCommitTrueupLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitLedgerPrepaidCommitManualLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	Reason    string    `json:"reason" api:"required"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_MANUAL".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Reason      respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitLedgerPrepaidCommitManualLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CommitLedgerPrepaidCommitManualLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitLedgerPostpaidCommitManualLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	Reason    string    `json:"reason" api:"required"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "POSTPAID_COMMIT_MANUAL".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Reason      respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitLedgerPostpaidCommitManualLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CommitLedgerPostpaidCommitManualLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitLedgerPostpaidCommitExpirationLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "POSTPAID_COMMIT_EXPIRATION".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitLedgerPostpaidCommitExpirationLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CommitLedgerPostpaidCommitExpirationLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitRateType string

const (
	CommitRateTypeCommitRate CommitRateType = "COMMIT_RATE"
	CommitRateTypeListRate   CommitRateType = "LIST_RATE"
)

type CommitRolledOverFrom struct {
	CommitID   string `json:"commit_id" api:"required" format:"uuid"`
	ContractID string `json:"contract_id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CommitID    respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitRolledOverFrom) RawJSON() string { return r.JSON.raw }
func (r *CommitRolledOverFrom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Optional attributes controlling how this commit interacts with spend trackers.
type CommitSpendTrackerAttributes struct {
	// If true, this commit is included in spend trackers with discounted set to
	// DISCOUNTED_ONLY
	CountsAsDiscounted bool `json:"counts_as_discounted" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CountsAsDiscounted respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitSpendTrackerAttributes) RawJSON() string { return r.JSON.raw }
func (r *CommitSpendTrackerAttributes) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The subscription configuration for this commit, if it was generated from a
// recurring commit with a subscription attached.
type CommitSubscriptionConfig struct {
	// Controls when a customer can access this commit when the attached subscription
	// is payment-gated. `BILLING_PERIOD_PAID` releases the commit after payment for
	// its billing period. `INITIAL_BILLING_PERIOD_PAID_ONLY` releases the commit after
	// the first payment.
	//
	// Any of "BILLING_PERIOD_PAID", "INITIAL_BILLING_PERIOD_PAID_ONLY".
	AccessPolicy string `json:"access_policy"`
	// Any of "INDIVIDUAL", "POOLED".
	Allocation              string                                          `json:"allocation"`
	ApplySeatIncreaseConfig CommitSubscriptionConfigApplySeatIncreaseConfig `json:"apply_seat_increase_config"`
	SubscriptionID          string                                          `json:"subscription_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AccessPolicy            respjson.Field
		Allocation              respjson.Field
		ApplySeatIncreaseConfig respjson.Field
		SubscriptionID          respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitSubscriptionConfig) RawJSON() string { return r.JSON.raw }
func (r *CommitSubscriptionConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitSubscriptionConfigApplySeatIncreaseConfig struct {
	// Indicates whether a mid-period seat increase should be prorated.
	IsProrated bool `json:"is_prorated" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IsProrated  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitSubscriptionConfigApplySeatIncreaseConfig) RawJSON() string { return r.JSON.raw }
func (r *CommitSubscriptionConfigApplySeatIncreaseConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitHierarchyConfiguration struct {
	ChildAccess CommitHierarchyConfigurationChildAccessUnion `json:"child_access" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ChildAccess respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitHierarchyConfiguration) RawJSON() string { return r.JSON.raw }
func (r *CommitHierarchyConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this CommitHierarchyConfiguration to a
// CommitHierarchyConfigurationParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// CommitHierarchyConfigurationParam.Overrides()
func (r CommitHierarchyConfiguration) ToParam() CommitHierarchyConfigurationParam {
	return param.Override[CommitHierarchyConfigurationParam](json.RawMessage(r.RawJSON()))
}

// CommitHierarchyConfigurationChildAccessUnion contains all possible properties
// and values from
// [CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll],
// [CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNone],
// [CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDs].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type CommitHierarchyConfigurationChildAccessUnion struct {
	Type string `json:"type"`
	// This field is from variant
	// [CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDs].
	ContractIDs []string `json:"contract_ids"`
	JSON        struct {
		Type        respjson.Field
		ContractIDs respjson.Field
		raw         string
	} `json:"-"`
}

func (u CommitHierarchyConfigurationChildAccessUnion) AsCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll() (v CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitHierarchyConfigurationChildAccessUnion) AsCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNone() (v CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNone) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CommitHierarchyConfigurationChildAccessUnion) AsCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDs() (v CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDs) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CommitHierarchyConfigurationChildAccessUnion) RawJSON() string { return u.JSON.raw }

func (r *CommitHierarchyConfigurationChildAccessUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll struct {
	// Any of "ALL".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll) RawJSON() string {
	return r.JSON.raw
}
func (r *CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNone struct {
	// Any of "NONE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNone) RawJSON() string {
	return r.JSON.raw
}
func (r *CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNone) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDs struct {
	ContractIDs []string `json:"contract_ids" api:"required" format:"uuid"`
	// Any of "CONTRACT_IDS".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContractIDs respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDs) RawJSON() string {
	return r.JSON.raw
}
func (r *CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDs) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property ChildAccess is required.
type CommitHierarchyConfigurationParam struct {
	ChildAccess CommitHierarchyConfigurationChildAccessUnionParam `json:"child_access,omitzero" api:"required"`
	paramObj
}

func (r CommitHierarchyConfigurationParam) MarshalJSON() (data []byte, err error) {
	type shadow CommitHierarchyConfigurationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CommitHierarchyConfigurationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type CommitHierarchyConfigurationChildAccessUnionParam struct {
	OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll         *CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam         `json:",omitzero,inline"`
	OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNone        *CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNoneParam        `json:",omitzero,inline"`
	OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDs *CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDsParam `json:",omitzero,inline"`
	paramUnion
}

func (u CommitHierarchyConfigurationChildAccessUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll, u.OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNone, u.OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDs)
}
func (u *CommitHierarchyConfigurationChildAccessUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *CommitHierarchyConfigurationChildAccessUnionParam) asAny() any {
	if !param.IsOmitted(u.OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll) {
		return u.OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll
	} else if !param.IsOmitted(u.OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNone) {
		return u.OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNone
	} else if !param.IsOmitted(u.OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDs) {
		return u.OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDs
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CommitHierarchyConfigurationChildAccessUnionParam) GetContractIDs() []string {
	if vt := u.OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDs; vt != nil {
		return vt.ContractIDs
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CommitHierarchyConfigurationChildAccessUnionParam) GetType() *string {
	if vt := u.OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNone; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDs; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// The property Type is required.
type CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam struct {
	// Any of "ALL".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam) MarshalJSON() (data []byte, err error) {
	type shadow CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam](
		"type", "ALL",
	)
}

// The property Type is required.
type CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNoneParam struct {
	// Any of "NONE".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNoneParam) MarshalJSON() (data []byte, err error) {
	type shadow CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNoneParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNoneParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessNoneParam](
		"type", "NONE",
	)
}

// The properties ContractIDs, Type are required.
type CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDsParam struct {
	ContractIDs []string `json:"contract_ids,omitzero" api:"required" format:"uuid"`
	// Any of "CONTRACT_IDS".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDsParam) MarshalJSON() (data []byte, err error) {
	type shadow CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessContractIDsParam](
		"type", "CONTRACT_IDS",
	)
}

// A distinct rate on the rate card. You can choose to use this rate rather than
// list rate when consuming a credit or commit.
type CommitRate struct {
	// Any of "FLAT", "PERCENTAGE", "SUBSCRIPTION", "TIERED", "TIERED_PERCENTAGE",
	// "CUSTOM".
	RateType CommitRateRateType `json:"rate_type" api:"required"`
	// Commit rate price. For FLAT rate_type, this must be >=0. For PERCENTAGE
	// rate_type, this is a decimal fraction, e.g. use 0.1 for 10%; this must be >=0
	// and <=1.
	Price float64 `json:"price"`
	// Only set for TIERED rate_type.
	Tiers []Tier `json:"tiers"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RateType    respjson.Field
		Price       respjson.Field
		Tiers       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitRate) RawJSON() string { return r.JSON.raw }
func (r *CommitRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this CommitRate to a CommitRateParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// CommitRateParam.Overrides()
func (r CommitRate) ToParam() CommitRateParam {
	return param.Override[CommitRateParam](json.RawMessage(r.RawJSON()))
}

type CommitRateRateType string

const (
	CommitRateRateTypeFlat             CommitRateRateType = "FLAT"
	CommitRateRateTypePercentage       CommitRateRateType = "PERCENTAGE"
	CommitRateRateTypeSubscription     CommitRateRateType = "SUBSCRIPTION"
	CommitRateRateTypeTiered           CommitRateRateType = "TIERED"
	CommitRateRateTypeTieredPercentage CommitRateRateType = "TIERED_PERCENTAGE"
	CommitRateRateTypeCustom           CommitRateRateType = "CUSTOM"
)

// A distinct rate on the rate card. You can choose to use this rate rather than
// list rate when consuming a credit or commit.
//
// The property RateType is required.
type CommitRateParam struct {
	// Any of "FLAT", "PERCENTAGE", "SUBSCRIPTION", "TIERED", "TIERED_PERCENTAGE",
	// "CUSTOM".
	RateType CommitRateRateType `json:"rate_type,omitzero" api:"required"`
	// Commit rate price. For FLAT rate_type, this must be >=0. For PERCENTAGE
	// rate_type, this is a decimal fraction, e.g. use 0.1 for 10%; this must be >=0
	// and <=1.
	Price param.Opt[float64] `json:"price,omitzero"`
	// Only set for TIERED rate_type.
	Tiers []TierParam `json:"tiers,omitzero"`
	paramObj
}

func (r CommitRateParam) MarshalJSON() (data []byte, err error) {
	type shadow CommitRateParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CommitRateParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitSpecifier struct {
	PresentationGroupValues map[string]string `json:"presentation_group_values"`
	PricingGroupValues      map[string]string `json:"pricing_group_values"`
	// If provided, the specifier will only apply to the product with the specified ID.
	ProductID string `json:"product_id" format:"uuid"`
	// If provided, the specifier will only apply to products with all the specified
	// tags.
	ProductTags []string `json:"product_tags"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PresentationGroupValues respjson.Field
		PricingGroupValues      respjson.Field
		ProductID               respjson.Field
		ProductTags             respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitSpecifier) RawJSON() string { return r.JSON.raw }
func (r *CommitSpecifier) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommitSpecifierInput struct {
	// If provided, the specifier will apply to product usage with these set of
	// presentation group values.
	PresentationGroupValues map[string]string `json:"presentation_group_values"`
	// If provided, the specifier will apply to product usage with these set of pricing
	// group values.
	PricingGroupValues map[string]string `json:"pricing_group_values"`
	// If provided, the specifier will only apply to the product with the specified ID.
	ProductID string `json:"product_id" format:"uuid"`
	// If provided, the specifier will only apply to products with all the specified
	// tags.
	ProductTags []string `json:"product_tags"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PresentationGroupValues respjson.Field
		PricingGroupValues      respjson.Field
		ProductID               respjson.Field
		ProductTags             respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommitSpecifierInput) RawJSON() string { return r.JSON.raw }
func (r *CommitSpecifierInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this CommitSpecifierInput to a CommitSpecifierInputParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// CommitSpecifierInputParam.Overrides()
func (r CommitSpecifierInput) ToParam() CommitSpecifierInputParam {
	return param.Override[CommitSpecifierInputParam](json.RawMessage(r.RawJSON()))
}

type CommitSpecifierInputParam struct {
	// If provided, the specifier will only apply to the product with the specified ID.
	ProductID param.Opt[string] `json:"product_id,omitzero" format:"uuid"`
	// If provided, the specifier will apply to product usage with these set of
	// presentation group values.
	PresentationGroupValues map[string]string `json:"presentation_group_values,omitzero"`
	// If provided, the specifier will apply to product usage with these set of pricing
	// group values.
	PricingGroupValues map[string]string `json:"pricing_group_values,omitzero"`
	// If provided, the specifier will only apply to products with all the specified
	// tags.
	ProductTags []string `json:"product_tags,omitzero"`
	paramObj
}

func (r CommitSpecifierInputParam) MarshalJSON() (data []byte, err error) {
	type shadow CommitSpecifierInputParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CommitSpecifierInputParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Contract struct {
	ID         string                    `json:"id" api:"required" format:"uuid"`
	Amendments []ContractAmendment       `json:"amendments" api:"required"`
	Current    ContractWithoutAmendments `json:"current" api:"required"`
	CustomerID string                    `json:"customer_id" api:"required" format:"uuid"`
	Initial    ContractWithoutAmendments `json:"initial" api:"required"`
	// RFC 3339 timestamp indicating when the contract was archived. If not returned,
	// the contract is not archived.
	ArchivedAt time.Time `json:"archived_at" format:"date-time"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields                         map[string]string                            `json:"custom_fields"`
	CustomerBillingProviderConfiguration ContractCustomerBillingProviderConfiguration `json:"customer_billing_provider_configuration"`
	// ID of the package this contract was created from, if applicable.
	PackageID                            string                               `json:"package_id" format:"uuid"`
	PrepaidBalanceThresholdConfiguration PrepaidBalanceThresholdConfiguration `json:"prepaid_balance_threshold_configuration"`
	// Determines which scheduled and commit charges to consolidate onto the Contract's
	// usage invoice. The charge's `timestamp` must match the usage invoice's
	// `ending_before` date for consolidation to occur. This field cannot be modified
	// after a Contract has been created. If this field is omitted, charges will appear
	// on a separate invoice from usage charges.
	//
	// For recurring fixed fees, such as a monthly platform fee, use a
	// [subscription](/guides/pricing-packaging/subscription/provision-your-customer)
	// with `billing_cycle_config.invoice_placement` set to `ON_USAGE_INVOICE` instead
	// of recurring scheduled charges with this field set to `ALL`. Metronome
	// recalculates a subscription's usage invoice line items from the current contract
	// each time it invoices, so the charges stay on the correct usage invoice after
	// contract edits such as end date changes or transitions. Use this field for
	// one-time scheduled charges and commit purchases, which subscriptions can't
	// represent.
	//
	// Any of "ALL".
	ScheduledChargesOnUsageInvoices ContractScheduledChargesOnUsageInvoices `json:"scheduled_charges_on_usage_invoices"`
	SpendThresholdConfiguration     SpendThresholdConfiguration             `json:"spend_threshold_configuration"`
	// Spend trackers attached to this contract.
	SpendTrackers []ContractSpendTracker `json:"spend_trackers"`
	// List of subscriptions on the contract.
	Subscriptions []Subscription `json:"subscriptions"`
	// Prevents the creation of duplicates. If a request to create a record is made
	// with a previously used uniqueness key, a new record will not be created and the
	// request will fail with a 409 error.
	UniquenessKey string `json:"uniqueness_key"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                                   respjson.Field
		Amendments                           respjson.Field
		Current                              respjson.Field
		CustomerID                           respjson.Field
		Initial                              respjson.Field
		ArchivedAt                           respjson.Field
		CustomFields                         respjson.Field
		CustomerBillingProviderConfiguration respjson.Field
		PackageID                            respjson.Field
		PrepaidBalanceThresholdConfiguration respjson.Field
		ScheduledChargesOnUsageInvoices      respjson.Field
		SpendThresholdConfiguration          respjson.Field
		SpendTrackers                        respjson.Field
		Subscriptions                        respjson.Field
		UniquenessKey                        respjson.Field
		ExtraFields                          map[string]respjson.Field
		raw                                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Contract) RawJSON() string { return r.JSON.raw }
func (r *Contract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractAmendment struct {
	ID               string            `json:"id" api:"required" format:"uuid"`
	Commits          []Commit          `json:"commits" api:"required"`
	CreatedAt        time.Time         `json:"created_at" api:"required" format:"date-time"`
	CreatedBy        string            `json:"created_by" api:"required"`
	Overrides        []Override        `json:"overrides" api:"required"`
	ScheduledCharges []ScheduledCharge `json:"scheduled_charges" api:"required"`
	StartingAt       time.Time         `json:"starting_at" api:"required" format:"date-time"`
	Credits          []Credit          `json:"credits"`
	// This field's availability is dependent on your client's configuration.
	Discounts []Discount `json:"discounts"`
	// This field's availability is dependent on your client's configuration.
	NetsuiteSalesOrderID string `json:"netsuite_sales_order_id"`
	// This field's availability is dependent on your client's configuration.
	ProfessionalServices []ProService `json:"professional_services"`
	// This field's availability is dependent on your client's configuration.
	ResellerRoyalties []ContractAmendmentResellerRoyalty `json:"reseller_royalties"`
	// This field's availability is dependent on your client's configuration.
	SalesforceOpportunityID string `json:"salesforce_opportunity_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		Commits                 respjson.Field
		CreatedAt               respjson.Field
		CreatedBy               respjson.Field
		Overrides               respjson.Field
		ScheduledCharges        respjson.Field
		StartingAt              respjson.Field
		Credits                 respjson.Field
		Discounts               respjson.Field
		NetsuiteSalesOrderID    respjson.Field
		ProfessionalServices    respjson.Field
		ResellerRoyalties       respjson.Field
		SalesforceOpportunityID respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractAmendment) RawJSON() string { return r.JSON.raw }
func (r *ContractAmendment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractAmendmentResellerRoyalty struct {
	// Any of "AWS", "AWS_PRO_SERVICE", "GCP", "GCP_PRO_SERVICE".
	ResellerType          string    `json:"reseller_type" api:"required"`
	AwsAccountNumber      string    `json:"aws_account_number"`
	AwsOfferID            string    `json:"aws_offer_id"`
	AwsPayerReferenceID   string    `json:"aws_payer_reference_id"`
	EndingBefore          time.Time `json:"ending_before" api:"nullable" format:"date-time"`
	Fraction              float64   `json:"fraction"`
	GcpAccountID          string    `json:"gcp_account_id"`
	GcpOfferID            string    `json:"gcp_offer_id"`
	NetsuiteResellerID    string    `json:"netsuite_reseller_id"`
	ResellerContractValue float64   `json:"reseller_contract_value"`
	StartingAt            time.Time `json:"starting_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ResellerType          respjson.Field
		AwsAccountNumber      respjson.Field
		AwsOfferID            respjson.Field
		AwsPayerReferenceID   respjson.Field
		EndingBefore          respjson.Field
		Fraction              respjson.Field
		GcpAccountID          respjson.Field
		GcpOfferID            respjson.Field
		NetsuiteResellerID    respjson.Field
		ResellerContractValue respjson.Field
		StartingAt            respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractAmendmentResellerRoyalty) RawJSON() string { return r.JSON.raw }
func (r *ContractAmendmentResellerRoyalty) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractCustomerBillingProviderConfiguration struct {
	// ID of this configuration; can be provided as the
	// billing_provider_configuration_id when creating a contract.
	ID         string    `json:"id" api:"required" format:"uuid"`
	ArchivedAt time.Time `json:"archived_at" api:"required" format:"date-time"`
	// The billing provider set for this configuration.
	//
	// Any of "aws_marketplace", "stripe", "netsuite", "custom", "azure_marketplace",
	// "quickbooks_online", "workday", "gcp_marketplace", "metronome".
	BillingProvider string `json:"billing_provider" api:"required"`
	// Configuration for the billing provider. The structure of this object is specific
	// to the billing provider.
	Configuration map[string]any `json:"configuration" api:"required"`
	CustomerID    string         `json:"customer_id" api:"required" format:"uuid"`
	// The method to use for delivering invoices to this customer.
	//
	// Any of "direct_to_billing_provider", "aws_sqs", "aws_sns".
	DeliveryMethod string `json:"delivery_method" api:"required"`
	// Configuration for the delivery method. The structure of this object is specific
	// to the delivery method.
	DeliveryMethodConfiguration map[string]any `json:"delivery_method_configuration" api:"required"`
	// ID of the delivery method to use for this customer.
	DeliveryMethodID string `json:"delivery_method_id" api:"required" format:"uuid"`
	// Rules that stop matching invoices from being sent to the billing provider.
	// Supported for Stripe, NetSuite, AWS Marketplace, Azure, and GCP billing provider
	// configurations. When omitted, every invoice is sent to the billing provider.
	// Stripe invoices can be force-sent after a rule suppresses them.
	UnbillableInvoicesConfiguration []ContractCustomerBillingProviderConfigurationUnbillableInvoicesConfiguration `json:"unbillable_invoices_configuration"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                              respjson.Field
		ArchivedAt                      respjson.Field
		BillingProvider                 respjson.Field
		Configuration                   respjson.Field
		CustomerID                      respjson.Field
		DeliveryMethod                  respjson.Field
		DeliveryMethodConfiguration     respjson.Field
		DeliveryMethodID                respjson.Field
		UnbillableInvoicesConfiguration respjson.Field
		ExtraFields                     map[string]respjson.Field
		raw                             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractCustomerBillingProviderConfiguration) RawJSON() string { return r.JSON.raw }
func (r *ContractCustomerBillingProviderConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An individual rule that, when evaluated to true, indicates that any invoices for
// this billing provider will not be sent to its associated destination for the
// associated contract. Rules only apply to the specified `invoice_type` (or all
// invoices if omitted) and `fiat_credit_type_id` (or all invoices if omitted).
// Rule precedence is evaluated from more specific to less specific. This method
// will fail with a 400 if multiple rules with the same specificity are included.
type ContractCustomerBillingProviderConfigurationUnbillableInvoicesConfiguration struct {
	// The type of invoice this rule applies to.
	//
	// Any of "USAGE", "SCHEDULED".
	InvoiceType string `json:"invoice_type" api:"required"`
	// Restricts the rule to invoices in this fiat currency. Omit for a catch-all rule
	// that applies to every currency of the `invoice_type`. Required when `max_amount`
	// is set.
	FiatCreditTypeID string `json:"fiat_credit_type_id" format:"uuid"`
	// A positive decimal, in the units of `fiat_credit_type_id`. Only invoices whose
	// total is at or below this amount are suppressed; a higher total is still sent to
	// the billing provider. When omitted, every matching invoice is suppressed
	// regardless of amount.
	MaxAmount float64 `json:"max_amount"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InvoiceType      respjson.Field
		FiatCreditTypeID respjson.Field
		MaxAmount        respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractCustomerBillingProviderConfigurationUnbillableInvoicesConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractCustomerBillingProviderConfigurationUnbillableInvoicesConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Determines which scheduled and commit charges to consolidate onto the Contract's
// usage invoice. The charge's `timestamp` must match the usage invoice's
// `ending_before` date for consolidation to occur. This field cannot be modified
// after a Contract has been created. If this field is omitted, charges will appear
// on a separate invoice from usage charges.
//
// For recurring fixed fees, such as a monthly platform fee, use a
// [subscription](/guides/pricing-packaging/subscription/provision-your-customer)
// with `billing_cycle_config.invoice_placement` set to `ON_USAGE_INVOICE` instead
// of recurring scheduled charges with this field set to `ALL`. Metronome
// recalculates a subscription's usage invoice line items from the current contract
// each time it invoices, so the charges stay on the correct usage invoice after
// contract edits such as end date changes or transitions. Use this field for
// one-time scheduled charges and commit purchases, which subscriptions can't
// represent.
type ContractScheduledChargesOnUsageInvoices string

const (
	ContractScheduledChargesOnUsageInvoicesAll ContractScheduledChargesOnUsageInvoices = "ALL"
)

type ContractSpendTracker struct {
	// Human-readable identifier, unique per contract.
	Alias                     string                                         `json:"alias" api:"required"`
	ApplicableSpendSpecifiers []ContractSpendTrackerApplicableSpendSpecifier `json:"applicable_spend_specifiers" api:"required"`
	CreditTypeID              string                                         `json:"credit_type_id" api:"required" format:"uuid"`
	// Any of "BILLING_PERIOD".
	ResetFrequency   string                               `json:"reset_frequency" api:"required"`
	AccumulatedSpend ContractSpendTrackerAccumulatedSpend `json:"accumulated_spend"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Alias                     respjson.Field
		ApplicableSpendSpecifiers respjson.Field
		CreditTypeID              respjson.Field
		ResetFrequency            respjson.Field
		AccumulatedSpend          respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractSpendTracker) RawJSON() string { return r.JSON.raw }
func (r *ContractSpendTracker) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractSpendTrackerApplicableSpendSpecifier struct {
	// Any of "THRESHOLD_RECHARGE", "MANUAL".
	Sources []string `json:"sources" api:"required"`
	// Any of "COMMIT_PURCHASE".
	SpendType string `json:"spend_type" api:"required"`
	// Any of "ANY", "DISCOUNTED_ONLY", "UNDISCOUNTED_ONLY".
	Discounted string `json:"discounted"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Sources     respjson.Field
		SpendType   respjson.Field
		Discounted  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractSpendTrackerApplicableSpendSpecifier) RawJSON() string { return r.JSON.raw }
func (r *ContractSpendTrackerApplicableSpendSpecifier) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractSpendTrackerAccumulatedSpend struct {
	Amount             float64   `json:"amount" api:"required"`
	PeriodEndingBefore time.Time `json:"period_ending_before" api:"required" format:"date-time"`
	PeriodStartingAt   time.Time `json:"period_starting_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount             respjson.Field
		PeriodEndingBefore respjson.Field
		PeriodStartingAt   respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractSpendTrackerAccumulatedSpend) RawJSON() string { return r.JSON.raw }
func (r *ContractSpendTrackerAccumulatedSpend) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2 struct {
	ID                     string                           `json:"id" api:"required" format:"uuid"`
	Commits                []ContractV2Commit               `json:"commits" api:"required"`
	CreatedAt              time.Time                        `json:"created_at" api:"required" format:"date-time"`
	CreatedBy              string                           `json:"created_by" api:"required"`
	CustomerID             string                           `json:"customer_id" api:"required" format:"uuid"`
	Overrides              []ContractV2Override             `json:"overrides" api:"required"`
	ScheduledCharges       []ScheduledCharge                `json:"scheduled_charges" api:"required"`
	StartingAt             time.Time                        `json:"starting_at" api:"required" format:"date-time"`
	Transitions            []ContractV2Transition           `json:"transitions" api:"required"`
	UsageFilter            []ContractV2UsageFilter          `json:"usage_filter" api:"required"`
	UsageStatementSchedule ContractV2UsageStatementSchedule `json:"usage_statement_schedule" api:"required"`
	ArchivedAt             time.Time                        `json:"archived_at" format:"date-time"`
	// The schedule of billing provider configuration changes on the contract, ordered
	// by effective_at ascending.
	BillingProviderConfigurationSchedule []ContractV2BillingProviderConfigurationSchedule `json:"billing_provider_configuration_schedule"`
	Credits                              []ContractV2Credit                               `json:"credits"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields                         map[string]string                              `json:"custom_fields"`
	CustomerBillingProviderConfiguration ContractV2CustomerBillingProviderConfiguration `json:"customer_billing_provider_configuration"`
	// This field's availability is dependent on your client's configuration.
	Discounts    []Discount `json:"discounts"`
	EndingBefore time.Time  `json:"ending_before" format:"date-time"`
	// Indicates whether there are more items than the limit for this endpoint. Use the
	// respective list endpoints to get the full lists.
	HasMore ContractV2HasMore `json:"has_more"`
	// Either a **parent** configuration with a list of children or a **child**
	// configuration with a single parent.
	HierarchyConfiguration ContractV2HierarchyConfigurationUnion `json:"hierarchy_configuration"`
	// Defaults to LOWEST_MULTIPLIER, which applies the greatest discount to list
	// prices automatically. EXPLICIT prioritization requires specifying priorities for
	// each multiplier; the one with the lowest priority value will be prioritized
	// first.
	//
	// Any of "LOWEST_MULTIPLIER", "EXPLICIT".
	MultiplierOverridePrioritization ContractV2MultiplierOverridePrioritization `json:"multiplier_override_prioritization"`
	Name                             string                                     `json:"name"`
	NetPaymentTermsDays              float64                                    `json:"net_payment_terms_days"`
	// This field's availability is dependent on your client's configuration.
	NetsuiteSalesOrderID                 string                                 `json:"netsuite_sales_order_id"`
	PrepaidBalanceThresholdConfiguration PrepaidBalanceThresholdConfigurationV2 `json:"prepaid_balance_threshold_configuration"`
	// Priority of the contract.
	Priority float64 `json:"priority"`
	// This field's availability is dependent on your client's configuration.
	ProfessionalServices []ProService                `json:"professional_services"`
	RateCardID           string                      `json:"rate_card_id" format:"uuid"`
	RecurringCommits     []ContractV2RecurringCommit `json:"recurring_commits"`
	RecurringCredits     []ContractV2RecurringCredit `json:"recurring_credits"`
	// This field's availability is dependent on your client's configuration.
	ResellerRoyalties []ContractV2ResellerRoyalty `json:"reseller_royalties"`
	// The schedule of revenue system configuration changes on the contract, ordered by
	// effective_at ascending.
	RevenueSystemConfigurationSchedule []ContractV2RevenueSystemConfigurationSchedule `json:"revenue_system_configuration_schedule"`
	// This field's availability is dependent on your client's configuration.
	SalesforceOpportunityID string `json:"salesforce_opportunity_id"`
	// Determines which scheduled and commit charges to consolidate onto the Contract's
	// usage invoice. The charge's `timestamp` must match the usage invoice's
	// `ending_before` date for consolidation to occur. This field cannot be modified
	// after a Contract has been created. If this field is omitted, charges will appear
	// on a separate invoice from usage charges.
	//
	// For recurring fixed fees, such as a monthly platform fee, use a
	// [subscription](/guides/pricing-packaging/subscription/provision-your-customer)
	// with `billing_cycle_config.invoice_placement` set to `ON_USAGE_INVOICE` instead
	// of recurring scheduled charges with this field set to `ALL`. Metronome
	// recalculates a subscription's usage invoice line items from the current contract
	// each time it invoices, so the charges stay on the correct usage invoice after
	// contract edits such as end date changes or transitions. Use this field for
	// one-time scheduled charges and commit purchases, which subscriptions can't
	// represent.
	//
	// Any of "ALL".
	ScheduledChargesOnUsageInvoices ContractV2ScheduledChargesOnUsageInvoices `json:"scheduled_charges_on_usage_invoices"`
	SpendThresholdConfiguration     SpendThresholdConfigurationV2             `json:"spend_threshold_configuration"`
	// Spend trackers attached to this contract.
	SpendTrackers []ContractV2SpendTracker `json:"spend_trackers"`
	// List of subscriptions on the contract.
	Subscriptions      []ContractV2Subscription `json:"subscriptions"`
	TotalContractValue float64                  `json:"total_contract_value"`
	// Optional uniqueness key to prevent duplicate contract creations.
	UniquenessKey string `json:"uniqueness_key"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                                   respjson.Field
		Commits                              respjson.Field
		CreatedAt                            respjson.Field
		CreatedBy                            respjson.Field
		CustomerID                           respjson.Field
		Overrides                            respjson.Field
		ScheduledCharges                     respjson.Field
		StartingAt                           respjson.Field
		Transitions                          respjson.Field
		UsageFilter                          respjson.Field
		UsageStatementSchedule               respjson.Field
		ArchivedAt                           respjson.Field
		BillingProviderConfigurationSchedule respjson.Field
		Credits                              respjson.Field
		CustomFields                         respjson.Field
		CustomerBillingProviderConfiguration respjson.Field
		Discounts                            respjson.Field
		EndingBefore                         respjson.Field
		HasMore                              respjson.Field
		HierarchyConfiguration               respjson.Field
		MultiplierOverridePrioritization     respjson.Field
		Name                                 respjson.Field
		NetPaymentTermsDays                  respjson.Field
		NetsuiteSalesOrderID                 respjson.Field
		PrepaidBalanceThresholdConfiguration respjson.Field
		Priority                             respjson.Field
		ProfessionalServices                 respjson.Field
		RateCardID                           respjson.Field
		RecurringCommits                     respjson.Field
		RecurringCredits                     respjson.Field
		ResellerRoyalties                    respjson.Field
		RevenueSystemConfigurationSchedule   respjson.Field
		SalesforceOpportunityID              respjson.Field
		ScheduledChargesOnUsageInvoices      respjson.Field
		SpendThresholdConfiguration          respjson.Field
		SpendTrackers                        respjson.Field
		Subscriptions                        respjson.Field
		TotalContractValue                   respjson.Field
		UniquenessKey                        respjson.Field
		ExtraFields                          map[string]respjson.Field
		raw                                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2) RawJSON() string { return r.JSON.raw }
func (r *ContractV2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2Commit struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// Timestamp of when the commit was created.
	//
	//   - Recurring commits: latter of commit service period date and parent commit
	//     start date
	//   - Rollover commits: when the new contract started
	CreatedAt time.Time               `json:"created_at" api:"required" format:"date-time"`
	Product   ContractV2CommitProduct `json:"product" api:"required"`
	// Any of "PREPAID", "POSTPAID".
	Type string `json:"type" api:"required"`
	// The schedule that the customer will gain access to the credits purposed with
	// this commit.
	AccessSchedule        ScheduleDuration `json:"access_schedule"`
	ApplicableContractIDs []string         `json:"applicable_contract_ids" format:"uuid"`
	ApplicableProductIDs  []string         `json:"applicable_product_ids" format:"uuid"`
	ApplicableProductTags []string         `json:"applicable_product_tags"`
	ArchivedAt            time.Time        `json:"archived_at" format:"date-time"`
	// The current balance of the credit or commit. This balance reflects the amount of
	// credit or commit that the customer has access to use at this moment - thus,
	// expired and upcoming credit or commit segments contribute 0 to the balance. The
	// balance will match the sum of all ledger entries with the exception of the case
	// where the sum of negative manual ledger entries exceeds the positive amount
	// remaining on the credit or commit - in that case, the balance will be 0. All
	// manual ledger entries associated with active credit or commit segments are
	// included in the balance, including future-dated manual ledger entries.
	Balance  float64                  `json:"balance"`
	Contract ContractV2CommitContract `json:"contract"`
	// The ratio of the amount paid for the commit to the amount of credit granted.
	CostBasis float64 `json:"cost_basis"`
	// The actor who created this commit. Omitted for system-generated commits such as
	// recurring commits, rollover commits, and threshold commits.
	CreatedBy string `json:"created_by"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields map[string]string `json:"custom_fields"`
	Description  string            `json:"description"`
	// Optional configuration for commit hierarchy access control
	HierarchyConfiguration CommitHierarchyConfiguration `json:"hierarchy_configuration"`
	// The contract that this commit will be billed on.
	InvoiceContract ContractV2CommitInvoiceContract `json:"invoice_contract"`
	// The schedule that the customer will be invoiced for this commit.
	InvoiceSchedule SchedulePointInTime `json:"invoice_schedule"`
	// A list of ordered events that impact the balance of a commit. For example, an
	// invoice deduction or a rollover.
	Ledger []ContractV2CommitLedgerUnion `json:"ledger"`
	Name   string                        `json:"name"`
	// This field's availability is dependent on your client's configuration.
	NetsuiteSalesOrderID string `json:"netsuite_sales_order_id"`
	// If multiple credits or commits are applicable, the one with the lower priority
	// will apply first.
	Priority float64 `json:"priority"`
	// Any of "COMMIT_RATE", "LIST_RATE".
	RateType string `json:"rate_type"`
	// The ID of the recurring commit that created this commit
	RecurringCommitID string                         `json:"recurring_commit_id" format:"uuid"`
	RolledOverFrom    ContractV2CommitRolledOverFrom `json:"rolled_over_from"`
	RolloverFraction  float64                        `json:"rollover_fraction"`
	// This field's availability is dependent on your client's configuration.
	SalesforceOpportunityID string `json:"salesforce_opportunity_id"`
	// List of filters that determine what kind of customer usage draws down a commit
	// or credit. A customer's usage needs to meet the condition of at least one of the
	// specifiers to contribute to a commit's or credit's drawdown.
	Specifiers []CommitSpecifier `json:"specifiers"`
	// Optional attributes controlling how this commit interacts with spend trackers.
	SpendTrackerAttributes ContractV2CommitSpendTrackerAttributes `json:"spend_tracker_attributes"`
	// Attach a subscription to the recurring commit/credit.
	SubscriptionConfig RecurringCommitSubscriptionConfig `json:"subscription_config"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		CreatedAt               respjson.Field
		Product                 respjson.Field
		Type                    respjson.Field
		AccessSchedule          respjson.Field
		ApplicableContractIDs   respjson.Field
		ApplicableProductIDs    respjson.Field
		ApplicableProductTags   respjson.Field
		ArchivedAt              respjson.Field
		Balance                 respjson.Field
		Contract                respjson.Field
		CostBasis               respjson.Field
		CreatedBy               respjson.Field
		CustomFields            respjson.Field
		Description             respjson.Field
		HierarchyConfiguration  respjson.Field
		InvoiceContract         respjson.Field
		InvoiceSchedule         respjson.Field
		Ledger                  respjson.Field
		Name                    respjson.Field
		NetsuiteSalesOrderID    respjson.Field
		Priority                respjson.Field
		RateType                respjson.Field
		RecurringCommitID       respjson.Field
		RolledOverFrom          respjson.Field
		RolloverFraction        respjson.Field
		SalesforceOpportunityID respjson.Field
		Specifiers              respjson.Field
		SpendTrackerAttributes  respjson.Field
		SubscriptionConfig      respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2Commit) RawJSON() string { return r.JSON.raw }
func (r *ContractV2Commit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitProduct struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitProduct) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CommitProduct) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitContract struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitContract) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CommitContract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The contract that this commit will be billed on.
type ContractV2CommitInvoiceContract struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitInvoiceContract) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CommitInvoiceContract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ContractV2CommitLedgerUnion contains all possible properties and values from
// [ContractV2CommitLedgerPrepaidCommitSegmentStartLedgerEntry],
// [ContractV2CommitLedgerPrepaidCommitAutomatedInvoiceDeductionLedgerEntry],
// [ContractV2CommitLedgerPrepaidCommitRolloverLedgerEntry],
// [ContractV2CommitLedgerPrepaidCommitExpirationLedgerEntry],
// [ContractV2CommitLedgerPrepaidCommitCanceledLedgerEntry],
// [ContractV2CommitLedgerPrepaidCommitCreditedLedgerEntry],
// [ContractV2CommitLedgerPrepaidCommitSeatBasedAdjustmentLedgerEntry],
// [ContractV2CommitLedgerPostpaidCommitInitialBalanceLedgerEntry],
// [ContractV2CommitLedgerPostpaidCommitAutomatedInvoiceDeductionLedgerEntry],
// [ContractV2CommitLedgerPostpaidCommitRolloverLedgerEntry],
// [ContractV2CommitLedgerPostpaidCommitTrueupLedgerEntry],
// [ContractV2CommitLedgerPrepaidCommitManualLedgerEntry],
// [ContractV2CommitLedgerPostpaidCommitManualLedgerEntry],
// [ContractV2CommitLedgerPostpaidCommitExpirationLedgerEntry].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ContractV2CommitLedgerUnion struct {
	Amount        float64   `json:"amount"`
	SegmentID     string    `json:"segment_id"`
	Timestamp     time.Time `json:"timestamp"`
	Type          string    `json:"type"`
	InvoiceID     string    `json:"invoice_id"`
	ContractID    string    `json:"contract_id"`
	NewContractID string    `json:"new_contract_id"`
	Reason        string    `json:"reason"`
	JSON          struct {
		Amount        respjson.Field
		SegmentID     respjson.Field
		Timestamp     respjson.Field
		Type          respjson.Field
		InvoiceID     respjson.Field
		ContractID    respjson.Field
		NewContractID respjson.Field
		Reason        respjson.Field
		raw           string
	} `json:"-"`
}

func (u ContractV2CommitLedgerUnion) AsContractV2CommitLedgerPrepaidCommitSegmentStartLedgerEntry() (v ContractV2CommitLedgerPrepaidCommitSegmentStartLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CommitLedgerUnion) AsContractV2CommitLedgerPrepaidCommitAutomatedInvoiceDeductionLedgerEntry() (v ContractV2CommitLedgerPrepaidCommitAutomatedInvoiceDeductionLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CommitLedgerUnion) AsContractV2CommitLedgerPrepaidCommitRolloverLedgerEntry() (v ContractV2CommitLedgerPrepaidCommitRolloverLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CommitLedgerUnion) AsContractV2CommitLedgerPrepaidCommitExpirationLedgerEntry() (v ContractV2CommitLedgerPrepaidCommitExpirationLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CommitLedgerUnion) AsContractV2CommitLedgerPrepaidCommitCanceledLedgerEntry() (v ContractV2CommitLedgerPrepaidCommitCanceledLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CommitLedgerUnion) AsContractV2CommitLedgerPrepaidCommitCreditedLedgerEntry() (v ContractV2CommitLedgerPrepaidCommitCreditedLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CommitLedgerUnion) AsContractV2CommitLedgerPrepaidCommitSeatBasedAdjustmentLedgerEntry() (v ContractV2CommitLedgerPrepaidCommitSeatBasedAdjustmentLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CommitLedgerUnion) AsContractV2CommitLedgerPostpaidCommitInitialBalanceLedgerEntry() (v ContractV2CommitLedgerPostpaidCommitInitialBalanceLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CommitLedgerUnion) AsContractV2CommitLedgerPostpaidCommitAutomatedInvoiceDeductionLedgerEntry() (v ContractV2CommitLedgerPostpaidCommitAutomatedInvoiceDeductionLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CommitLedgerUnion) AsContractV2CommitLedgerPostpaidCommitRolloverLedgerEntry() (v ContractV2CommitLedgerPostpaidCommitRolloverLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CommitLedgerUnion) AsContractV2CommitLedgerPostpaidCommitTrueupLedgerEntry() (v ContractV2CommitLedgerPostpaidCommitTrueupLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CommitLedgerUnion) AsContractV2CommitLedgerPrepaidCommitManualLedgerEntry() (v ContractV2CommitLedgerPrepaidCommitManualLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CommitLedgerUnion) AsContractV2CommitLedgerPostpaidCommitManualLedgerEntry() (v ContractV2CommitLedgerPostpaidCommitManualLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CommitLedgerUnion) AsContractV2CommitLedgerPostpaidCommitExpirationLedgerEntry() (v ContractV2CommitLedgerPostpaidCommitExpirationLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ContractV2CommitLedgerUnion) RawJSON() string { return u.JSON.raw }

func (r *ContractV2CommitLedgerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitLedgerPrepaidCommitSegmentStartLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_SEGMENT_START".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitLedgerPrepaidCommitSegmentStartLedgerEntry) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2CommitLedgerPrepaidCommitSegmentStartLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitLedgerPrepaidCommitAutomatedInvoiceDeductionLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_AUTOMATED_INVOICE_DEDUCTION".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitLedgerPrepaidCommitAutomatedInvoiceDeductionLedgerEntry) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2CommitLedgerPrepaidCommitAutomatedInvoiceDeductionLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitLedgerPrepaidCommitRolloverLedgerEntry struct {
	Amount        float64   `json:"amount" api:"required"`
	NewContractID string    `json:"new_contract_id" api:"required" format:"uuid"`
	SegmentID     string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp     time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_ROLLOVER".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount        respjson.Field
		NewContractID respjson.Field
		SegmentID     respjson.Field
		Timestamp     respjson.Field
		Type          respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitLedgerPrepaidCommitRolloverLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CommitLedgerPrepaidCommitRolloverLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitLedgerPrepaidCommitExpirationLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_EXPIRATION".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitLedgerPrepaidCommitExpirationLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CommitLedgerPrepaidCommitExpirationLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitLedgerPrepaidCommitCanceledLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_CANCELED".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitLedgerPrepaidCommitCanceledLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CommitLedgerPrepaidCommitCanceledLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitLedgerPrepaidCommitCreditedLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_CREDITED".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitLedgerPrepaidCommitCreditedLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CommitLedgerPrepaidCommitCreditedLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitLedgerPrepaidCommitSeatBasedAdjustmentLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_SEAT_BASED_ADJUSTMENT".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitLedgerPrepaidCommitSeatBasedAdjustmentLedgerEntry) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2CommitLedgerPrepaidCommitSeatBasedAdjustmentLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitLedgerPostpaidCommitInitialBalanceLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "POSTPAID_COMMIT_INITIAL_BALANCE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitLedgerPostpaidCommitInitialBalanceLedgerEntry) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2CommitLedgerPostpaidCommitInitialBalanceLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitLedgerPostpaidCommitAutomatedInvoiceDeductionLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "POSTPAID_COMMIT_AUTOMATED_INVOICE_DEDUCTION".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitLedgerPostpaidCommitAutomatedInvoiceDeductionLedgerEntry) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2CommitLedgerPostpaidCommitAutomatedInvoiceDeductionLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitLedgerPostpaidCommitRolloverLedgerEntry struct {
	Amount        float64   `json:"amount" api:"required"`
	NewContractID string    `json:"new_contract_id" api:"required" format:"uuid"`
	SegmentID     string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp     time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "POSTPAID_COMMIT_ROLLOVER".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount        respjson.Field
		NewContractID respjson.Field
		SegmentID     respjson.Field
		Timestamp     respjson.Field
		Type          respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitLedgerPostpaidCommitRolloverLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CommitLedgerPostpaidCommitRolloverLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitLedgerPostpaidCommitTrueupLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "POSTPAID_COMMIT_TRUEUP".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitLedgerPostpaidCommitTrueupLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CommitLedgerPostpaidCommitTrueupLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitLedgerPrepaidCommitManualLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	Reason    string    `json:"reason" api:"required"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "PREPAID_COMMIT_MANUAL".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Reason      respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitLedgerPrepaidCommitManualLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CommitLedgerPrepaidCommitManualLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitLedgerPostpaidCommitManualLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	Reason    string    `json:"reason" api:"required"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "POSTPAID_COMMIT_MANUAL".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Reason      respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitLedgerPostpaidCommitManualLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CommitLedgerPostpaidCommitManualLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitLedgerPostpaidCommitExpirationLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "POSTPAID_COMMIT_EXPIRATION".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitLedgerPostpaidCommitExpirationLedgerEntry) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2CommitLedgerPostpaidCommitExpirationLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CommitRolledOverFrom struct {
	CommitID   string `json:"commit_id" api:"required" format:"uuid"`
	ContractID string `json:"contract_id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CommitID    respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitRolledOverFrom) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CommitRolledOverFrom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Optional attributes controlling how this commit interacts with spend trackers.
type ContractV2CommitSpendTrackerAttributes struct {
	// If true, this commit is included in spend trackers with discounted set to
	// DISCOUNTED_ONLY
	CountsAsDiscounted bool `json:"counts_as_discounted" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CountsAsDiscounted respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CommitSpendTrackerAttributes) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CommitSpendTrackerAttributes) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2Override struct {
	ID                    string                                `json:"id" api:"required" format:"uuid"`
	CreatedAt             time.Time                             `json:"created_at" api:"required" format:"date-time"`
	StartingAt            time.Time                             `json:"starting_at" api:"required" format:"date-time"`
	ApplicableProductTags []string                              `json:"applicable_product_tags"`
	EndingBefore          time.Time                             `json:"ending_before" format:"date-time"`
	Entitled              bool                                  `json:"entitled"`
	IsCommitSpecific      bool                                  `json:"is_commit_specific"`
	Multiplier            float64                               `json:"multiplier"`
	OverrideSpecifiers    []ContractV2OverrideOverrideSpecifier `json:"override_specifiers"`
	OverrideTiers         []OverrideTier                        `json:"override_tiers"`
	OverwriteRate         ContractV2OverrideOverwriteRate       `json:"overwrite_rate"`
	Priority              float64                               `json:"priority"`
	Product               ContractV2OverrideProduct             `json:"product"`
	// Any of "COMMIT_RATE", "LIST_RATE".
	Target string `json:"target"`
	// Any of "OVERWRITE", "MULTIPLIER", "TIERED".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		CreatedAt             respjson.Field
		StartingAt            respjson.Field
		ApplicableProductTags respjson.Field
		EndingBefore          respjson.Field
		Entitled              respjson.Field
		IsCommitSpecific      respjson.Field
		Multiplier            respjson.Field
		OverrideSpecifiers    respjson.Field
		OverrideTiers         respjson.Field
		OverwriteRate         respjson.Field
		Priority              respjson.Field
		Product               respjson.Field
		Target                respjson.Field
		Type                  respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2Override) RawJSON() string { return r.JSON.raw }
func (r *ContractV2Override) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2OverrideOverrideSpecifier struct {
	AnyCommitOrCreditIDs []string `json:"any_commit_or_credit_ids"`
	// Any of "MONTHLY", "QUARTERLY", "SEMI_ANNUAL", "ANNUAL", "WEEKLY".
	BillingFrequency        string            `json:"billing_frequency"`
	CommitIDs               []string          `json:"commit_ids"`
	PresentationGroupValues map[string]string `json:"presentation_group_values"`
	PricingGroupValues      map[string]string `json:"pricing_group_values"`
	ProductID               string            `json:"product_id" format:"uuid"`
	ProductTags             []string          `json:"product_tags"`
	RecurringCommitIDs      []string          `json:"recurring_commit_ids"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AnyCommitOrCreditIDs    respjson.Field
		BillingFrequency        respjson.Field
		CommitIDs               respjson.Field
		PresentationGroupValues respjson.Field
		PricingGroupValues      respjson.Field
		ProductID               respjson.Field
		ProductTags             respjson.Field
		RecurringCommitIDs      respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2OverrideOverrideSpecifier) RawJSON() string { return r.JSON.raw }
func (r *ContractV2OverrideOverrideSpecifier) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2OverrideOverwriteRate struct {
	// Any of "FLAT", "PERCENTAGE", "SUBSCRIPTION", "TIERED", "TIERED_PERCENTAGE",
	// "CUSTOM".
	RateType   string         `json:"rate_type" api:"required"`
	CreditType CreditTypeData `json:"credit_type"`
	// Only set for CUSTOM rate_type. This field is interpreted by custom rate
	// processors.
	CustomRate map[string]any `json:"custom_rate"`
	// Default proration configuration. Only valid for SUBSCRIPTION rate_type. Must be
	// set to true.
	IsProrated bool `json:"is_prorated"`
	// Default price. For FLAT rate_type, this must be >=0. For PERCENTAGE rate_type,
	// this is a decimal fraction, e.g. use 0.1 for 10%; this must be >=0 and <=1.
	Price float64 `json:"price"`
	// Default quantity. For SUBSCRIPTION rate_type, this must be >=0.
	Quantity float64 `json:"quantity"`
	// Only set for TIERED rate_type.
	Tiers []Tier `json:"tiers"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RateType    respjson.Field
		CreditType  respjson.Field
		CustomRate  respjson.Field
		IsProrated  respjson.Field
		Price       respjson.Field
		Quantity    respjson.Field
		Tiers       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2OverrideOverwriteRate) RawJSON() string { return r.JSON.raw }
func (r *ContractV2OverrideOverwriteRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2OverrideProduct struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2OverrideProduct) RawJSON() string { return r.JSON.raw }
func (r *ContractV2OverrideProduct) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2Transition struct {
	FromContractID string `json:"from_contract_id" api:"required" format:"uuid"`
	ToContractID   string `json:"to_contract_id" api:"required" format:"uuid"`
	// Any of "RENEWAL".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FromContractID respjson.Field
		ToContractID   respjson.Field
		Type           respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2Transition) RawJSON() string { return r.JSON.raw }
func (r *ContractV2Transition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2UsageFilter struct {
	GroupKey    string   `json:"group_key" api:"required"`
	GroupValues []string `json:"group_values" api:"required"`
	// This will match contract starting_at value if usage filter is active from the
	// beginning of the contract.
	StartingAt time.Time `json:"starting_at" api:"required" format:"date-time"`
	// This will match contract ending_before value if usage filter is active until the
	// end of the contract. It will be undefined if the contract is open-ended.
	EndingBefore time.Time `json:"ending_before" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		GroupKey     respjson.Field
		GroupValues  respjson.Field
		StartingAt   respjson.Field
		EndingBefore respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2UsageFilter) RawJSON() string { return r.JSON.raw }
func (r *ContractV2UsageFilter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2UsageStatementSchedule struct {
	// Contract usage statements follow a selected cadence based on this date.
	BillingAnchorDate time.Time `json:"billing_anchor_date" api:"required" format:"date-time"`
	// Any of "MONTHLY", "QUARTERLY", "SEMI_ANNUAL", "ANNUAL", "WEEKLY".
	Frequency string `json:"frequency" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BillingAnchorDate respjson.Field
		Frequency         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2UsageStatementSchedule) RawJSON() string { return r.JSON.raw }
func (r *ContractV2UsageStatementSchedule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2BillingProviderConfigurationSchedule struct {
	BillingProviderConfiguration ContractV2BillingProviderConfigurationScheduleBillingProviderConfiguration `json:"billing_provider_configuration" api:"required"`
	// The date this billing provider configuration became or becomes active.
	EffectiveAt time.Time `json:"effective_at" api:"required" format:"date-time"`
	// The date this billing provider configuration is superseded by the next entry.
	// Null for the last entry in the schedule.
	EffectiveUntil time.Time `json:"effective_until" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BillingProviderConfiguration respjson.Field
		EffectiveAt                  respjson.Field
		EffectiveUntil               respjson.Field
		ExtraFields                  map[string]respjson.Field
		raw                          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2BillingProviderConfigurationSchedule) RawJSON() string { return r.JSON.raw }
func (r *ContractV2BillingProviderConfigurationSchedule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2BillingProviderConfigurationScheduleBillingProviderConfiguration struct {
	// ID of this configuration; can be provided as the
	// billing_provider_configuration_id when creating a contract.
	ID         string    `json:"id" api:"required" format:"uuid"`
	ArchivedAt time.Time `json:"archived_at" api:"required" format:"date-time"`
	// The billing provider set for this configuration.
	//
	// Any of "aws_marketplace", "stripe", "netsuite", "custom", "azure_marketplace",
	// "quickbooks_online", "workday", "gcp_marketplace", "metronome".
	BillingProvider string `json:"billing_provider" api:"required"`
	// Configuration for the billing provider. The structure of this object is specific
	// to the billing provider.
	Configuration map[string]any `json:"configuration" api:"required"`
	CustomerID    string         `json:"customer_id" api:"required" format:"uuid"`
	// The method to use for delivering invoices to this customer.
	//
	// Any of "direct_to_billing_provider", "aws_sqs", "aws_sns".
	DeliveryMethod string `json:"delivery_method" api:"required"`
	// Configuration for the delivery method. The structure of this object is specific
	// to the delivery method.
	DeliveryMethodConfiguration map[string]any `json:"delivery_method_configuration" api:"required"`
	// ID of the delivery method to use for this customer.
	DeliveryMethodID string `json:"delivery_method_id" api:"required" format:"uuid"`
	// Rules that stop matching invoices from being sent to the billing provider.
	// Supported for Stripe, NetSuite, AWS Marketplace, Azure, and GCP billing provider
	// configurations. When omitted, every invoice is sent to the billing provider.
	// Stripe invoices can be force-sent after a rule suppresses them.
	UnbillableInvoicesConfiguration []ContractV2BillingProviderConfigurationScheduleBillingProviderConfigurationUnbillableInvoicesConfiguration `json:"unbillable_invoices_configuration"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                              respjson.Field
		ArchivedAt                      respjson.Field
		BillingProvider                 respjson.Field
		Configuration                   respjson.Field
		CustomerID                      respjson.Field
		DeliveryMethod                  respjson.Field
		DeliveryMethodConfiguration     respjson.Field
		DeliveryMethodID                respjson.Field
		UnbillableInvoicesConfiguration respjson.Field
		ExtraFields                     map[string]respjson.Field
		raw                             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2BillingProviderConfigurationScheduleBillingProviderConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2BillingProviderConfigurationScheduleBillingProviderConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An individual rule that, when evaluated to true, indicates that any invoices for
// this billing provider will not be sent to its associated destination for the
// associated contract. Rules only apply to the specified `invoice_type` (or all
// invoices if omitted) and `fiat_credit_type_id` (or all invoices if omitted).
// Rule precedence is evaluated from more specific to less specific. This method
// will fail with a 400 if multiple rules with the same specificity are included.
type ContractV2BillingProviderConfigurationScheduleBillingProviderConfigurationUnbillableInvoicesConfiguration struct {
	// The type of invoice this rule applies to.
	//
	// Any of "USAGE", "SCHEDULED".
	InvoiceType string `json:"invoice_type" api:"required"`
	// Restricts the rule to invoices in this fiat currency. Omit for a catch-all rule
	// that applies to every currency of the `invoice_type`. Required when `max_amount`
	// is set.
	FiatCreditTypeID string `json:"fiat_credit_type_id" format:"uuid"`
	// A positive decimal, in the units of `fiat_credit_type_id`. Only invoices whose
	// total is at or below this amount are suppressed; a higher total is still sent to
	// the billing provider. When omitted, every matching invoice is suppressed
	// regardless of amount.
	MaxAmount float64 `json:"max_amount"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InvoiceType      respjson.Field
		FiatCreditTypeID respjson.Field
		MaxAmount        respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2BillingProviderConfigurationScheduleBillingProviderConfigurationUnbillableInvoicesConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2BillingProviderConfigurationScheduleBillingProviderConfigurationUnbillableInvoicesConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2Credit struct {
	ID      string                  `json:"id" api:"required" format:"uuid"`
	Product ContractV2CreditProduct `json:"product" api:"required"`
	// Any of "CREDIT".
	Type string `json:"type" api:"required"`
	// The schedule that the customer will gain access to the credits.
	AccessSchedule        ScheduleDuration `json:"access_schedule"`
	ApplicableContractIDs []string         `json:"applicable_contract_ids" format:"uuid"`
	ApplicableProductIDs  []string         `json:"applicable_product_ids" format:"uuid"`
	ApplicableProductTags []string         `json:"applicable_product_tags"`
	ArchivedAt            time.Time        `json:"archived_at" format:"date-time"`
	// The current balance of the credit or commit. This balance reflects the amount of
	// credit or commit that the customer has access to use at this moment - thus,
	// expired and upcoming credit or commit segments contribute 0 to the balance. The
	// balance will match the sum of all ledger entries with the exception of the case
	// where the sum of negative manual ledger entries exceeds the positive amount
	// remaining on the credit or commit - in that case, the balance will be 0. All
	// manual ledger entries associated with active credit or commit segments are
	// included in the balance, including future-dated manual ledger entries.
	Balance  float64                  `json:"balance"`
	Contract ContractV2CreditContract `json:"contract"`
	// Timestamp of when the credit was created.
	//
	//   - Recurring credits: latter of credit service period date and parent credit
	//     start date
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// The actor who created this credit. Omitted for system-generated credits such as
	// recurring credits.
	CreatedBy string `json:"created_by"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields map[string]string `json:"custom_fields"`
	Description  string            `json:"description"`
	// Optional configuration for credit hierarchy access control
	HierarchyConfiguration CommitHierarchyConfiguration `json:"hierarchy_configuration"`
	// A list of ordered events that impact the balance of a credit. For example, an
	// invoice deduction or an expiration.
	Ledger []ContractV2CreditLedgerUnion `json:"ledger"`
	Name   string                        `json:"name"`
	// This field's availability is dependent on your client's configuration.
	NetsuiteSalesOrderID string `json:"netsuite_sales_order_id"`
	// If multiple credits or commits are applicable, the one with the lower priority
	// will apply first.
	Priority float64 `json:"priority"`
	// The ID of the recurring credit that created this credit
	RecurringCreditID string                         `json:"recurring_credit_id" format:"uuid"`
	RolledOverFrom    ContractV2CreditRolledOverFrom `json:"rolled_over_from"`
	// This field's availability is dependent on your client's configuration.
	SalesforceOpportunityID string `json:"salesforce_opportunity_id"`
	// List of filters that determine what kind of customer usage draws down a commit
	// or credit. A customer's usage needs to meet the condition of at least one of the
	// specifiers to contribute to a commit's or credit's drawdown.
	Specifiers []CommitSpecifier `json:"specifiers"`
	// Attach a subscription to the recurring commit/credit.
	SubscriptionConfig RecurringCommitSubscriptionConfig `json:"subscription_config"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		Product                 respjson.Field
		Type                    respjson.Field
		AccessSchedule          respjson.Field
		ApplicableContractIDs   respjson.Field
		ApplicableProductIDs    respjson.Field
		ApplicableProductTags   respjson.Field
		ArchivedAt              respjson.Field
		Balance                 respjson.Field
		Contract                respjson.Field
		CreatedAt               respjson.Field
		CreatedBy               respjson.Field
		CustomFields            respjson.Field
		Description             respjson.Field
		HierarchyConfiguration  respjson.Field
		Ledger                  respjson.Field
		Name                    respjson.Field
		NetsuiteSalesOrderID    respjson.Field
		Priority                respjson.Field
		RecurringCreditID       respjson.Field
		RolledOverFrom          respjson.Field
		SalesforceOpportunityID respjson.Field
		Specifiers              respjson.Field
		SubscriptionConfig      respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2Credit) RawJSON() string { return r.JSON.raw }
func (r *ContractV2Credit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CreditProduct struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CreditProduct) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CreditProduct) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CreditContract struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CreditContract) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CreditContract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ContractV2CreditLedgerUnion contains all possible properties and values from
// [ContractV2CreditLedgerCreditSegmentStartLedgerEntry],
// [ContractV2CreditLedgerCreditAutomatedInvoiceDeductionLedgerEntry],
// [ContractV2CreditLedgerCreditExpirationLedgerEntry],
// [ContractV2CreditLedgerCreditCanceledLedgerEntry],
// [ContractV2CreditLedgerCreditCreditedLedgerEntry],
// [ContractV2CreditLedgerCreditManualLedgerEntry],
// [ContractV2CreditLedgerCreditSeatBasedAdjustmentLedgerEntry],
// [ContractV2CreditLedgerCreditRolloverLedgerEntry].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ContractV2CreditLedgerUnion struct {
	Amount     float64   `json:"amount"`
	SegmentID  string    `json:"segment_id"`
	Timestamp  time.Time `json:"timestamp"`
	Type       string    `json:"type"`
	InvoiceID  string    `json:"invoice_id"`
	ContractID string    `json:"contract_id"`
	// This field is from variant [ContractV2CreditLedgerCreditManualLedgerEntry].
	Reason string `json:"reason"`
	// This field is from variant [ContractV2CreditLedgerCreditRolloverLedgerEntry].
	NewContractID string `json:"new_contract_id"`
	JSON          struct {
		Amount        respjson.Field
		SegmentID     respjson.Field
		Timestamp     respjson.Field
		Type          respjson.Field
		InvoiceID     respjson.Field
		ContractID    respjson.Field
		Reason        respjson.Field
		NewContractID respjson.Field
		raw           string
	} `json:"-"`
}

func (u ContractV2CreditLedgerUnion) AsContractV2CreditLedgerCreditSegmentStartLedgerEntry() (v ContractV2CreditLedgerCreditSegmentStartLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CreditLedgerUnion) AsContractV2CreditLedgerCreditAutomatedInvoiceDeductionLedgerEntry() (v ContractV2CreditLedgerCreditAutomatedInvoiceDeductionLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CreditLedgerUnion) AsContractV2CreditLedgerCreditExpirationLedgerEntry() (v ContractV2CreditLedgerCreditExpirationLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CreditLedgerUnion) AsContractV2CreditLedgerCreditCanceledLedgerEntry() (v ContractV2CreditLedgerCreditCanceledLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CreditLedgerUnion) AsContractV2CreditLedgerCreditCreditedLedgerEntry() (v ContractV2CreditLedgerCreditCreditedLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CreditLedgerUnion) AsContractV2CreditLedgerCreditManualLedgerEntry() (v ContractV2CreditLedgerCreditManualLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CreditLedgerUnion) AsContractV2CreditLedgerCreditSeatBasedAdjustmentLedgerEntry() (v ContractV2CreditLedgerCreditSeatBasedAdjustmentLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2CreditLedgerUnion) AsContractV2CreditLedgerCreditRolloverLedgerEntry() (v ContractV2CreditLedgerCreditRolloverLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ContractV2CreditLedgerUnion) RawJSON() string { return u.JSON.raw }

func (r *ContractV2CreditLedgerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CreditLedgerCreditSegmentStartLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_SEGMENT_START".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CreditLedgerCreditSegmentStartLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CreditLedgerCreditSegmentStartLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CreditLedgerCreditAutomatedInvoiceDeductionLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_AUTOMATED_INVOICE_DEDUCTION".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CreditLedgerCreditAutomatedInvoiceDeductionLedgerEntry) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2CreditLedgerCreditAutomatedInvoiceDeductionLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CreditLedgerCreditExpirationLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_EXPIRATION".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CreditLedgerCreditExpirationLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CreditLedgerCreditExpirationLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CreditLedgerCreditCanceledLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_CANCELED".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CreditLedgerCreditCanceledLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CreditLedgerCreditCanceledLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CreditLedgerCreditCreditedLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_CREDITED".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CreditLedgerCreditCreditedLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CreditLedgerCreditCreditedLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CreditLedgerCreditManualLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	Reason    string    `json:"reason" api:"required"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_MANUAL".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Reason      respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CreditLedgerCreditManualLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CreditLedgerCreditManualLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CreditLedgerCreditSeatBasedAdjustmentLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_SEAT_BASED_ADJUSTMENT".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CreditLedgerCreditSeatBasedAdjustmentLedgerEntry) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2CreditLedgerCreditSeatBasedAdjustmentLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CreditLedgerCreditRolloverLedgerEntry struct {
	Amount        float64   `json:"amount" api:"required"`
	NewContractID string    `json:"new_contract_id" api:"required" format:"uuid"`
	SegmentID     string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp     time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_ROLLOVER".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount        respjson.Field
		NewContractID respjson.Field
		SegmentID     respjson.Field
		Timestamp     respjson.Field
		Type          respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CreditLedgerCreditRolloverLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CreditLedgerCreditRolloverLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CreditRolledOverFrom struct {
	ContractID string `json:"contract_id" api:"required" format:"uuid"`
	CreditID   string `json:"credit_id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContractID  respjson.Field
		CreditID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CreditRolledOverFrom) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CreditRolledOverFrom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2CustomerBillingProviderConfiguration struct {
	// ID of this configuration; can be provided as the
	// billing_provider_configuration_id when creating a contract.
	ID         string    `json:"id" api:"required" format:"uuid"`
	ArchivedAt time.Time `json:"archived_at" api:"required" format:"date-time"`
	// The billing provider set for this configuration.
	//
	// Any of "aws_marketplace", "stripe", "netsuite", "custom", "azure_marketplace",
	// "quickbooks_online", "workday", "gcp_marketplace", "metronome".
	BillingProvider string `json:"billing_provider" api:"required"`
	// Configuration for the billing provider. The structure of this object is specific
	// to the billing provider.
	Configuration map[string]any `json:"configuration" api:"required"`
	CustomerID    string         `json:"customer_id" api:"required" format:"uuid"`
	// The method to use for delivering invoices to this customer.
	//
	// Any of "direct_to_billing_provider", "aws_sqs", "aws_sns".
	DeliveryMethod string `json:"delivery_method" api:"required"`
	// Configuration for the delivery method. The structure of this object is specific
	// to the delivery method.
	DeliveryMethodConfiguration map[string]any `json:"delivery_method_configuration" api:"required"`
	// ID of the delivery method to use for this customer.
	DeliveryMethodID string `json:"delivery_method_id" api:"required" format:"uuid"`
	// Rules that stop matching invoices from being sent to the billing provider.
	// Supported for Stripe, NetSuite, AWS Marketplace, Azure, and GCP billing provider
	// configurations. When omitted, every invoice is sent to the billing provider.
	// Stripe invoices can be force-sent after a rule suppresses them.
	UnbillableInvoicesConfiguration []ContractV2CustomerBillingProviderConfigurationUnbillableInvoicesConfiguration `json:"unbillable_invoices_configuration"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                              respjson.Field
		ArchivedAt                      respjson.Field
		BillingProvider                 respjson.Field
		Configuration                   respjson.Field
		CustomerID                      respjson.Field
		DeliveryMethod                  respjson.Field
		DeliveryMethodConfiguration     respjson.Field
		DeliveryMethodID                respjson.Field
		UnbillableInvoicesConfiguration respjson.Field
		ExtraFields                     map[string]respjson.Field
		raw                             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CustomerBillingProviderConfiguration) RawJSON() string { return r.JSON.raw }
func (r *ContractV2CustomerBillingProviderConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An individual rule that, when evaluated to true, indicates that any invoices for
// this billing provider will not be sent to its associated destination for the
// associated contract. Rules only apply to the specified `invoice_type` (or all
// invoices if omitted) and `fiat_credit_type_id` (or all invoices if omitted).
// Rule precedence is evaluated from more specific to less specific. This method
// will fail with a 400 if multiple rules with the same specificity are included.
type ContractV2CustomerBillingProviderConfigurationUnbillableInvoicesConfiguration struct {
	// The type of invoice this rule applies to.
	//
	// Any of "USAGE", "SCHEDULED".
	InvoiceType string `json:"invoice_type" api:"required"`
	// Restricts the rule to invoices in this fiat currency. Omit for a catch-all rule
	// that applies to every currency of the `invoice_type`. Required when `max_amount`
	// is set.
	FiatCreditTypeID string `json:"fiat_credit_type_id" format:"uuid"`
	// A positive decimal, in the units of `fiat_credit_type_id`. Only invoices whose
	// total is at or below this amount are suppressed; a higher total is still sent to
	// the billing provider. When omitted, every matching invoice is suppressed
	// regardless of amount.
	MaxAmount float64 `json:"max_amount"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InvoiceType      respjson.Field
		FiatCreditTypeID respjson.Field
		MaxAmount        respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2CustomerBillingProviderConfigurationUnbillableInvoicesConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2CustomerBillingProviderConfigurationUnbillableInvoicesConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Indicates whether there are more items than the limit for this endpoint. Use the
// respective list endpoints to get the full lists.
type ContractV2HasMore struct {
	// Whether there are more commits on this contract than the limit for this
	// endpoint. Use the /contracts/customerCommits/list endpoint to get the full list
	// of commits.
	Commits bool `json:"commits" api:"required"`
	// Whether there are more credits on this contract than the limit for this
	// endpoint. Use the /contracts/customerCredits/list endpoint to get the full list
	// of credits.
	Credits bool `json:"credits" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Commits     respjson.Field
		Credits     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2HasMore) RawJSON() string { return r.JSON.raw }
func (r *ContractV2HasMore) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ContractV2HierarchyConfigurationUnion contains all possible properties and
// values from [ContractV2HierarchyConfigurationParentHierarchyConfiguration],
// [ContractV2HierarchyConfigurationChildHierarchyConfigurationV2].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ContractV2HierarchyConfigurationUnion struct {
	// This field is from variant
	// [ContractV2HierarchyConfigurationParentHierarchyConfiguration].
	Children []ContractV2HierarchyConfigurationParentHierarchyConfigurationChild `json:"children"`
	// This field is from variant
	// [ContractV2HierarchyConfigurationParentHierarchyConfiguration].
	ParentBehavior ContractV2HierarchyConfigurationParentHierarchyConfigurationParentBehavior `json:"parent_behavior"`
	// This field is from variant
	// [ContractV2HierarchyConfigurationChildHierarchyConfigurationV2].
	Parent ContractV2HierarchyConfigurationChildHierarchyConfigurationV2Parent `json:"parent"`
	// This field is from variant
	// [ContractV2HierarchyConfigurationChildHierarchyConfigurationV2].
	Payer string `json:"payer"`
	// This field is from variant
	// [ContractV2HierarchyConfigurationChildHierarchyConfigurationV2].
	UsageStatementBehavior string `json:"usage_statement_behavior"`
	JSON                   struct {
		Children               respjson.Field
		ParentBehavior         respjson.Field
		Parent                 respjson.Field
		Payer                  respjson.Field
		UsageStatementBehavior respjson.Field
		raw                    string
	} `json:"-"`
}

func (u ContractV2HierarchyConfigurationUnion) AsContractV2HierarchyConfigurationParentHierarchyConfiguration() (v ContractV2HierarchyConfigurationParentHierarchyConfiguration) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContractV2HierarchyConfigurationUnion) AsContractV2HierarchyConfigurationChildHierarchyConfigurationV2() (v ContractV2HierarchyConfigurationChildHierarchyConfigurationV2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ContractV2HierarchyConfigurationUnion) RawJSON() string { return u.JSON.raw }

func (r *ContractV2HierarchyConfigurationUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2HierarchyConfigurationParentHierarchyConfiguration struct {
	// List of contracts that belong to this parent.
	Children       []ContractV2HierarchyConfigurationParentHierarchyConfigurationChild        `json:"children" api:"required"`
	ParentBehavior ContractV2HierarchyConfigurationParentHierarchyConfigurationParentBehavior `json:"parent_behavior"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Children       respjson.Field
		ParentBehavior respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2HierarchyConfigurationParentHierarchyConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2HierarchyConfigurationParentHierarchyConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2HierarchyConfigurationParentHierarchyConfigurationChild struct {
	ContractID string `json:"contract_id" api:"required" format:"uuid"`
	CustomerID string `json:"customer_id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContractID  respjson.Field
		CustomerID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2HierarchyConfigurationParentHierarchyConfigurationChild) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2HierarchyConfigurationParentHierarchyConfigurationChild) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2HierarchyConfigurationParentHierarchyConfigurationParentBehavior struct {
	// Indicates the desired behavior of consolidated invoices generated by the parent
	// in a customer hierarchy
	//
	// **CONCATENATE**: Statements on the invoices of child customers will be appended
	// to the consolidated invoice
	//
	// **NONE**: Do not generate consolidated invoices
	//
	// Any of "CONCATENATE", "NONE".
	InvoiceConsolidationType string `json:"invoice_consolidation_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InvoiceConsolidationType respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2HierarchyConfigurationParentHierarchyConfigurationParentBehavior) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2HierarchyConfigurationParentHierarchyConfigurationParentBehavior) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2HierarchyConfigurationChildHierarchyConfigurationV2 struct {
	// The single parent contract/customer for this child.
	Parent ContractV2HierarchyConfigurationChildHierarchyConfigurationV2Parent `json:"parent" api:"required"`
	// Indicates which customer should pay for the child's invoice charges **SELF**:
	// The child pays for its own invoice charges **PARENT**: The parent pays for the
	// child's invoice charges
	//
	// Any of "SELF", "PARENT".
	Payer string `json:"payer"`
	// Indicates the behavior of the child's invoice statements on the parent's
	// invoices.
	//
	// **CONSOLIDATE**: Child's invoice statements will be added to parent's
	// consolidated invoices
	//
	// **SEPARATE**: Child's invoice statements will appear not appear on parent's
	// consolidated invoices
	//
	// Any of "CONSOLIDATE", "SEPARATE".
	UsageStatementBehavior string `json:"usage_statement_behavior"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Parent                 respjson.Field
		Payer                  respjson.Field
		UsageStatementBehavior respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2HierarchyConfigurationChildHierarchyConfigurationV2) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2HierarchyConfigurationChildHierarchyConfigurationV2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The single parent contract/customer for this child.
type ContractV2HierarchyConfigurationChildHierarchyConfigurationV2Parent struct {
	ContractID string `json:"contract_id" api:"required" format:"uuid"`
	CustomerID string `json:"customer_id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContractID  respjson.Field
		CustomerID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2HierarchyConfigurationChildHierarchyConfigurationV2Parent) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2HierarchyConfigurationChildHierarchyConfigurationV2Parent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Defaults to LOWEST_MULTIPLIER, which applies the greatest discount to list
// prices automatically. EXPLICIT prioritization requires specifying priorities for
// each multiplier; the one with the lowest priority value will be prioritized
// first.
type ContractV2MultiplierOverridePrioritization string

const (
	ContractV2MultiplierOverridePrioritizationLowestMultiplier ContractV2MultiplierOverridePrioritization = "LOWEST_MULTIPLIER"
	ContractV2MultiplierOverridePrioritizationExplicit         ContractV2MultiplierOverridePrioritization = "EXPLICIT"
)

type ContractV2RecurringCommit struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// The amount of commit to grant.
	AccessAmount ContractV2RecurringCommitAccessAmount `json:"access_amount" api:"required"`
	// The date this recurring commit's billing periods are anchored to.
	AnchorDate time.Time `json:"anchor_date" api:"required" format:"date-time"`
	// The amount of time the created commits will be valid for
	CommitDuration ContractV2RecurringCommitCommitDuration `json:"commit_duration" api:"required"`
	// Will be passed down to the individual commits
	Priority float64                          `json:"priority" api:"required"`
	Product  ContractV2RecurringCommitProduct `json:"product" api:"required"`
	// Whether the created commits will use the commit rate or list rate
	//
	// Any of "COMMIT_RATE", "LIST_RATE".
	RateType string `json:"rate_type" api:"required"`
	// Determines the start time for the first commit
	StartingAt time.Time `json:"starting_at" api:"required" format:"date-time"`
	// Will be passed down to the individual commits
	ApplicableProductIDs []string `json:"applicable_product_ids" format:"uuid"`
	// Will be passed down to the individual commits
	ApplicableProductTags []string                          `json:"applicable_product_tags"`
	Contract              ContractV2RecurringCommitContract `json:"contract"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields map[string]string `json:"custom_fields"`
	// Will be passed down to the individual commits
	Description string `json:"description"`
	// Determines when the contract will stop creating recurring commits. Optional
	EndingBefore time.Time `json:"ending_before" format:"date-time"`
	// Optional configuration for recurring credit hierarchy access control
	HierarchyConfiguration CommitHierarchyConfiguration `json:"hierarchy_configuration"`
	// The amount the customer should be billed for the commit. Not required.
	InvoiceAmount ContractV2RecurringCommitInvoiceAmount `json:"invoice_amount"`
	// Displayed on invoices. Will be passed through to the individual commits
	Name string `json:"name"`
	// Will be passed down to the individual commits
	NetsuiteSalesOrderID string `json:"netsuite_sales_order_id"`
	// Determines whether the first and last commit will be prorated. If not provided,
	// the default is FIRST_AND_LAST (i.e. prorate both the first and last commits).
	//
	// Any of "NONE", "FIRST", "LAST", "FIRST_AND_LAST".
	Proration string `json:"proration"`
	// Rounding configuration for prorated recurring commit amounts.
	ProrationRounding ContractV2RecurringCommitProrationRounding `json:"proration_rounding" api:"nullable"`
	// The frequency at which the recurring commits will be created. If not provided: -
	// The commits will be created on the usage invoice frequency. If provided: - The
	// period defined in the duration will correspond to this frequency. - Commits will
	// be created aligned with the recurring commit's starting_at rather than the usage
	// invoice dates. - Daily recurring commits have a limit of one per contract, and
	// are unable to be created with seat-based subscriptions
	//
	// Any of "MONTHLY", "QUARTERLY", "SEMI_ANNUAL", "ANNUAL", "WEEKLY", "DAILY".
	RecurrenceFrequency string `json:"recurrence_frequency"`
	// Will be passed down to the individual commits. This controls how much of an
	// individual unexpired commit will roll over upon contract transition. Must be
	// between 0 and 1.
	RolloverFraction float64 `json:"rollover_fraction"`
	// List of filters that determine what kind of customer usage draws down a commit
	// or credit. A customer's usage needs to meet the condition of at least one of the
	// specifiers to contribute to a commit's or credit's drawdown.
	Specifiers []CommitSpecifier `json:"specifiers"`
	// Attach a subscription to the recurring commit/credit.
	SubscriptionConfig RecurringCommitSubscriptionConfig `json:"subscription_config"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		AccessAmount           respjson.Field
		AnchorDate             respjson.Field
		CommitDuration         respjson.Field
		Priority               respjson.Field
		Product                respjson.Field
		RateType               respjson.Field
		StartingAt             respjson.Field
		ApplicableProductIDs   respjson.Field
		ApplicableProductTags  respjson.Field
		Contract               respjson.Field
		CustomFields           respjson.Field
		Description            respjson.Field
		EndingBefore           respjson.Field
		HierarchyConfiguration respjson.Field
		InvoiceAmount          respjson.Field
		Name                   respjson.Field
		NetsuiteSalesOrderID   respjson.Field
		Proration              respjson.Field
		ProrationRounding      respjson.Field
		RecurrenceFrequency    respjson.Field
		RolloverFraction       respjson.Field
		Specifiers             respjson.Field
		SubscriptionConfig     respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCommit) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCommit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The amount of commit to grant.
type ContractV2RecurringCommitAccessAmount struct {
	// This ID identifies the credit type for the access amount. Quantity-based
	// recurring commits and credits return the null credit type UUID.
	CreditTypeID string  `json:"credit_type_id" api:"required" format:"uuid"`
	UnitPrice    float64 `json:"unit_price" api:"required"`
	// Indicates how the balance of child commits is drawn down. `SPEND` deducts the
	// dollar cost of usage. `QUANTITY` deducts the number of units used.
	//
	// Any of "SPEND", "QUANTITY".
	AccessType string  `json:"access_type"`
	Quantity   float64 `json:"quantity"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditTypeID respjson.Field
		UnitPrice    respjson.Field
		AccessType   respjson.Field
		Quantity     respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCommitAccessAmount) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCommitAccessAmount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The amount of time the created commits will be valid for
type ContractV2RecurringCommitCommitDuration struct {
	Value float64 `json:"value" api:"required"`
	// Any of "PERIODS".
	Unit string `json:"unit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Value       respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCommitCommitDuration) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCommitCommitDuration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2RecurringCommitProduct struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCommitProduct) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCommitProduct) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2RecurringCommitContract struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCommitContract) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCommitContract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The amount the customer should be billed for the commit. Not required.
type ContractV2RecurringCommitInvoiceAmount struct {
	CreditTypeID string  `json:"credit_type_id" api:"required" format:"uuid"`
	Quantity     float64 `json:"quantity" api:"required"`
	UnitPrice    float64 `json:"unit_price" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditTypeID respjson.Field
		Quantity     respjson.Field
		UnitPrice    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCommitInvoiceAmount) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCommitInvoiceAmount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Rounding configuration for prorated recurring commit amounts.
type ContractV2RecurringCommitProrationRounding struct {
	Access  ContractV2RecurringCommitProrationRoundingAccess  `json:"access"`
	Invoice ContractV2RecurringCommitProrationRoundingInvoice `json:"invoice"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Access      respjson.Field
		Invoice     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCommitProrationRounding) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCommitProrationRounding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2RecurringCommitProrationRoundingAccess struct {
	// Number of decimal places to round to. Applied directly to the stored monetary
	// representation. Negative values round to powers of 10 (e.g., -2 rounds to
	// nearest 100 in the stored unit).
	DecimalPlaces float64 `json:"decimal_places" api:"required"`
	// Any of "HALF_UP", "FLOOR", "CEILING".
	RoundingMethod string `json:"rounding_method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DecimalPlaces  respjson.Field
		RoundingMethod respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCommitProrationRoundingAccess) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCommitProrationRoundingAccess) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2RecurringCommitProrationRoundingInvoice struct {
	// Number of decimal places to round to. Applied directly to the stored monetary
	// representation. Negative values round to powers of 10 (e.g., -2 rounds to
	// nearest 100 in the stored unit).
	DecimalPlaces float64 `json:"decimal_places" api:"required"`
	// Any of "HALF_UP", "FLOOR", "CEILING".
	RoundingMethod string `json:"rounding_method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DecimalPlaces  respjson.Field
		RoundingMethod respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCommitProrationRoundingInvoice) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCommitProrationRoundingInvoice) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2RecurringCredit struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// The amount of commit to grant.
	AccessAmount ContractV2RecurringCreditAccessAmount `json:"access_amount" api:"required"`
	// The date this recurring commit's billing periods are anchored to.
	AnchorDate time.Time `json:"anchor_date" api:"required" format:"date-time"`
	// The amount of time the created commits will be valid for
	CommitDuration ContractV2RecurringCreditCommitDuration `json:"commit_duration" api:"required"`
	// Will be passed down to the individual commits
	Priority float64                          `json:"priority" api:"required"`
	Product  ContractV2RecurringCreditProduct `json:"product" api:"required"`
	// Whether the created commits will use the commit rate or list rate
	//
	// Any of "COMMIT_RATE", "LIST_RATE".
	RateType string `json:"rate_type" api:"required"`
	// Determines the start time for the first commit
	StartingAt time.Time `json:"starting_at" api:"required" format:"date-time"`
	// Will be passed down to the individual commits
	ApplicableProductIDs []string `json:"applicable_product_ids" format:"uuid"`
	// Will be passed down to the individual commits
	ApplicableProductTags []string                          `json:"applicable_product_tags"`
	Contract              ContractV2RecurringCreditContract `json:"contract"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields map[string]string `json:"custom_fields"`
	// Will be passed down to the individual commits
	Description string `json:"description"`
	// Determines when the contract will stop creating recurring commits. Optional
	EndingBefore time.Time `json:"ending_before" format:"date-time"`
	// Optional configuration for recurring credit hierarchy access control
	HierarchyConfiguration CommitHierarchyConfiguration `json:"hierarchy_configuration"`
	// Displayed on invoices. Will be passed through to the individual commits
	Name string `json:"name"`
	// Will be passed down to the individual commits
	NetsuiteSalesOrderID string `json:"netsuite_sales_order_id"`
	// Determines whether the first and last commit will be prorated. If not provided,
	// the default is FIRST_AND_LAST (i.e. prorate both the first and last commits).
	//
	// Any of "NONE", "FIRST", "LAST", "FIRST_AND_LAST".
	Proration string `json:"proration"`
	// Rounding configuration for prorated recurring credit amounts.
	ProrationRounding ContractV2RecurringCreditProrationRounding `json:"proration_rounding" api:"nullable"`
	// The frequency at which the recurring commits will be created. If not provided: -
	// The commits will be created on the usage invoice frequency. If provided: - The
	// period defined in the duration will correspond to this frequency. - Commits will
	// be created aligned with the recurring commit's starting_at rather than the usage
	// invoice dates. - Daily recurring commits have a limit of one per contract, and
	// are unable to be created with seat-based subscriptions
	//
	// Any of "MONTHLY", "QUARTERLY", "SEMI_ANNUAL", "ANNUAL", "WEEKLY", "DAILY".
	RecurrenceFrequency string `json:"recurrence_frequency"`
	// Will be passed down to the individual commits. This controls how much of an
	// individual unexpired commit will roll over upon contract transition. Must be
	// between 0 and 1.
	RolloverFraction float64 `json:"rollover_fraction"`
	// List of filters that determine what kind of customer usage draws down a commit
	// or credit. A customer's usage needs to meet the condition of at least one of the
	// specifiers to contribute to a commit's or credit's drawdown.
	Specifiers []CommitSpecifier `json:"specifiers"`
	// Attach a subscription to the recurring commit/credit.
	SubscriptionConfig RecurringCommitSubscriptionConfig `json:"subscription_config"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		AccessAmount           respjson.Field
		AnchorDate             respjson.Field
		CommitDuration         respjson.Field
		Priority               respjson.Field
		Product                respjson.Field
		RateType               respjson.Field
		StartingAt             respjson.Field
		ApplicableProductIDs   respjson.Field
		ApplicableProductTags  respjson.Field
		Contract               respjson.Field
		CustomFields           respjson.Field
		Description            respjson.Field
		EndingBefore           respjson.Field
		HierarchyConfiguration respjson.Field
		Name                   respjson.Field
		NetsuiteSalesOrderID   respjson.Field
		Proration              respjson.Field
		ProrationRounding      respjson.Field
		RecurrenceFrequency    respjson.Field
		RolloverFraction       respjson.Field
		Specifiers             respjson.Field
		SubscriptionConfig     respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCredit) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCredit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The amount of commit to grant.
type ContractV2RecurringCreditAccessAmount struct {
	// This ID identifies the credit type for the access amount. Quantity-based
	// recurring commits and credits return the null credit type UUID.
	CreditTypeID string  `json:"credit_type_id" api:"required" format:"uuid"`
	UnitPrice    float64 `json:"unit_price" api:"required"`
	// Indicates how the balance of child commits is drawn down. `SPEND` deducts the
	// dollar cost of usage. `QUANTITY` deducts the number of units used.
	//
	// Any of "SPEND", "QUANTITY".
	AccessType string  `json:"access_type"`
	Quantity   float64 `json:"quantity"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditTypeID respjson.Field
		UnitPrice    respjson.Field
		AccessType   respjson.Field
		Quantity     respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCreditAccessAmount) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCreditAccessAmount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The amount of time the created commits will be valid for
type ContractV2RecurringCreditCommitDuration struct {
	Value float64 `json:"value" api:"required"`
	// Any of "PERIODS".
	Unit string `json:"unit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Value       respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCreditCommitDuration) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCreditCommitDuration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2RecurringCreditProduct struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCreditProduct) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCreditProduct) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2RecurringCreditContract struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCreditContract) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCreditContract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Rounding configuration for prorated recurring credit amounts.
type ContractV2RecurringCreditProrationRounding struct {
	Access ContractV2RecurringCreditProrationRoundingAccess `json:"access"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Access      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCreditProrationRounding) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCreditProrationRounding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2RecurringCreditProrationRoundingAccess struct {
	// Number of decimal places to round to. Applied directly to the stored monetary
	// representation. Negative values round to powers of 10 (e.g., -2 rounds to
	// nearest 100 in the stored unit).
	DecimalPlaces float64 `json:"decimal_places" api:"required"`
	// Any of "HALF_UP", "FLOOR", "CEILING".
	RoundingMethod string `json:"rounding_method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DecimalPlaces  respjson.Field
		RoundingMethod respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RecurringCreditProrationRoundingAccess) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RecurringCreditProrationRoundingAccess) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2ResellerRoyalty struct {
	// Any of "AWS", "AWS_PRO_SERVICE", "GCP", "GCP_PRO_SERVICE".
	ResellerType string                             `json:"reseller_type" api:"required"`
	Segments     []ContractV2ResellerRoyaltySegment `json:"segments" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ResellerType respjson.Field
		Segments     respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2ResellerRoyalty) RawJSON() string { return r.JSON.raw }
func (r *ContractV2ResellerRoyalty) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2ResellerRoyaltySegment struct {
	Fraction           float64 `json:"fraction" api:"required"`
	NetsuiteResellerID string  `json:"netsuite_reseller_id" api:"required"`
	// Any of "AWS", "AWS_PRO_SERVICE", "GCP", "GCP_PRO_SERVICE".
	ResellerType          string    `json:"reseller_type" api:"required"`
	StartingAt            time.Time `json:"starting_at" api:"required" format:"date-time"`
	ApplicableProductIDs  []string  `json:"applicable_product_ids"`
	ApplicableProductTags []string  `json:"applicable_product_tags"`
	AwsAccountNumber      string    `json:"aws_account_number"`
	AwsOfferID            string    `json:"aws_offer_id"`
	AwsPayerReferenceID   string    `json:"aws_payer_reference_id"`
	EndingBefore          time.Time `json:"ending_before" format:"date-time"`
	GcpAccountID          string    `json:"gcp_account_id"`
	GcpOfferID            string    `json:"gcp_offer_id"`
	ResellerContractValue float64   `json:"reseller_contract_value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Fraction              respjson.Field
		NetsuiteResellerID    respjson.Field
		ResellerType          respjson.Field
		StartingAt            respjson.Field
		ApplicableProductIDs  respjson.Field
		ApplicableProductTags respjson.Field
		AwsAccountNumber      respjson.Field
		AwsOfferID            respjson.Field
		AwsPayerReferenceID   respjson.Field
		EndingBefore          respjson.Field
		GcpAccountID          respjson.Field
		GcpOfferID            respjson.Field
		ResellerContractValue respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2ResellerRoyaltySegment) RawJSON() string { return r.JSON.raw }
func (r *ContractV2ResellerRoyaltySegment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2RevenueSystemConfigurationSchedule struct {
	// The date this revenue system configuration became or becomes active.
	EffectiveAt                time.Time                                                              `json:"effective_at" api:"required" format:"date-time"`
	RevenueSystemConfiguration ContractV2RevenueSystemConfigurationScheduleRevenueSystemConfiguration `json:"revenue_system_configuration" api:"required"`
	// The date this revenue system configuration is superseded by the next entry. Null
	// for the last entry in the schedule.
	EffectiveUntil time.Time `json:"effective_until" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EffectiveAt                respjson.Field
		RevenueSystemConfiguration respjson.Field
		EffectiveUntil             respjson.Field
		ExtraFields                map[string]respjson.Field
		raw                        string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RevenueSystemConfigurationSchedule) RawJSON() string { return r.JSON.raw }
func (r *ContractV2RevenueSystemConfigurationSchedule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2RevenueSystemConfigurationScheduleRevenueSystemConfiguration struct {
	// ID of the revenue system configuration.
	ID string `json:"id" api:"required" format:"uuid"`
	// Configuration for the revenue system. The structure of this object is specific
	// to the provider.
	Configuration map[string]any `json:"configuration" api:"required"`
	CustomerID    string         `json:"customer_id" api:"required" format:"uuid"`
	// ID of the delivery method used for this customer configuration.
	DeliveryMethodID string `json:"delivery_method_id" api:"required" format:"uuid"`
	// The revenue system provider (e.g. netsuite).
	//
	// Any of "netsuite".
	Provider   string    `json:"provider" api:"required"`
	ArchivedAt time.Time `json:"archived_at" api:"nullable" format:"date-time"`
	// The method to use for delivering data to the revenue system.
	//
	// Any of "direct_to_billing_provider", "aws_sqs", "aws_sns".
	DeliveryMethod string `json:"delivery_method"`
	// Configuration for the delivery method. The structure of this object is specific
	// to the delivery method.
	DeliveryMethodConfiguration map[string]any `json:"delivery_method_configuration"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                          respjson.Field
		Configuration               respjson.Field
		CustomerID                  respjson.Field
		DeliveryMethodID            respjson.Field
		Provider                    respjson.Field
		ArchivedAt                  respjson.Field
		DeliveryMethod              respjson.Field
		DeliveryMethodConfiguration respjson.Field
		ExtraFields                 map[string]respjson.Field
		raw                         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2RevenueSystemConfigurationScheduleRevenueSystemConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractV2RevenueSystemConfigurationScheduleRevenueSystemConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Determines which scheduled and commit charges to consolidate onto the Contract's
// usage invoice. The charge's `timestamp` must match the usage invoice's
// `ending_before` date for consolidation to occur. This field cannot be modified
// after a Contract has been created. If this field is omitted, charges will appear
// on a separate invoice from usage charges.
//
// For recurring fixed fees, such as a monthly platform fee, use a
// [subscription](/guides/pricing-packaging/subscription/provision-your-customer)
// with `billing_cycle_config.invoice_placement` set to `ON_USAGE_INVOICE` instead
// of recurring scheduled charges with this field set to `ALL`. Metronome
// recalculates a subscription's usage invoice line items from the current contract
// each time it invoices, so the charges stay on the correct usage invoice after
// contract edits such as end date changes or transitions. Use this field for
// one-time scheduled charges and commit purchases, which subscriptions can't
// represent.
type ContractV2ScheduledChargesOnUsageInvoices string

const (
	ContractV2ScheduledChargesOnUsageInvoicesAll ContractV2ScheduledChargesOnUsageInvoices = "ALL"
)

type ContractV2SpendTracker struct {
	// Human-readable identifier, unique per contract.
	Alias                     string                                           `json:"alias" api:"required"`
	ApplicableSpendSpecifiers []ContractV2SpendTrackerApplicableSpendSpecifier `json:"applicable_spend_specifiers" api:"required"`
	CreditTypeID              string                                           `json:"credit_type_id" api:"required" format:"uuid"`
	// Any of "BILLING_PERIOD".
	ResetFrequency   string                                 `json:"reset_frequency" api:"required"`
	AccumulatedSpend ContractV2SpendTrackerAccumulatedSpend `json:"accumulated_spend"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Alias                     respjson.Field
		ApplicableSpendSpecifiers respjson.Field
		CreditTypeID              respjson.Field
		ResetFrequency            respjson.Field
		AccumulatedSpend          respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SpendTracker) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SpendTracker) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2SpendTrackerApplicableSpendSpecifier struct {
	// Any of "THRESHOLD_RECHARGE", "MANUAL".
	Sources []string `json:"sources" api:"required"`
	// Any of "COMMIT_PURCHASE".
	SpendType string `json:"spend_type" api:"required"`
	// Any of "ANY", "DISCOUNTED_ONLY", "UNDISCOUNTED_ONLY".
	Discounted string `json:"discounted"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Sources     respjson.Field
		SpendType   respjson.Field
		Discounted  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SpendTrackerApplicableSpendSpecifier) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SpendTrackerApplicableSpendSpecifier) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2SpendTrackerAccumulatedSpend struct {
	Amount             float64   `json:"amount" api:"required"`
	PeriodEndingBefore time.Time `json:"period_ending_before" api:"required" format:"date-time"`
	PeriodStartingAt   time.Time `json:"period_starting_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount             respjson.Field
		PeriodEndingBefore respjson.Field
		PeriodStartingAt   respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SpendTrackerAccumulatedSpend) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SpendTrackerAccumulatedSpend) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2Subscription struct {
	// Previous, current, and next billing periods for the subscription.
	BillingPeriods ContractV2SubscriptionBillingPeriods `json:"billing_periods" api:"required"`
	// Any of "ADVANCE", "ARREARS".
	CollectionSchedule string                          `json:"collection_schedule" api:"required"`
	CreatedAt          time.Time                       `json:"created_at" api:"required" format:"date-time"`
	Proration          ContractV2SubscriptionProration `json:"proration" api:"required"`
	// Determines how the subscription's quantity is controlled. Defaults to
	// QUANTITY_ONLY. **QUANTITY_ONLY**: The subscription quantity is specified
	// directly on the subscription. `initial_quantity` must be provided with this
	// option. Compatible with recurring commits/credits that use POOLED allocation.
	// **SEAT_BASED**: Use when you want to pass specific seat identifiers (e.g. add
	// user_123) to increment and decrement a subscription quantity, rather than
	// directly providing the quantity. You must use a **SEAT_BASED** subscription to
	// use a linked recurring credit with an allocation per seat. `seat_config` must be
	// provided with this option.
	//
	// Any of "SEAT_BASED", "QUANTITY_ONLY".
	QuantityManagementMode string `json:"quantity_management_mode" api:"required"`
	// List of quantity schedule items for the subscription. Only includes the current
	// quantity and future quantity changes.
	QuantitySchedule   []ContractV2SubscriptionQuantitySchedule `json:"quantity_schedule" api:"required"`
	StartingAt         time.Time                                `json:"starting_at" api:"required" format:"date-time"`
	SubscriptionRate   ContractV2SubscriptionSubscriptionRate   `json:"subscription_rate" api:"required"`
	ID                 string                                   `json:"id" format:"uuid"`
	BillingCycleConfig ContractV2SubscriptionBillingCycleConfig `json:"billing_cycle_config"`
	// If provided, the subscription's price will be in terms of this custom pricing
	// unit instead of the fiat currency.
	CustomCreditTypeID string `json:"custom_credit_type_id" format:"uuid"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields      map[string]string                       `json:"custom_fields"`
	Description       string                                  `json:"description"`
	EndingBefore      time.Time                               `json:"ending_before" format:"date-time"`
	FiatCreditTypeID  string                                  `json:"fiat_credit_type_id" format:"uuid"`
	Name              string                                  `json:"name"`
	PaidQuantity      float64                                 `json:"paid_quantity"`
	PaymentGateConfig ContractV2SubscriptionPaymentGateConfig `json:"payment_gate_config"`
	// Custom fields from the subscription product referenced by
	// `subscription_rate.product`. These are distinct from the subscription instance's
	// `custom_fields`.
	ProductCustomFields map[string]string                `json:"product_custom_fields"`
	SeatConfig          ContractV2SubscriptionSeatConfig `json:"seat_config"`
	// Any of "NOT_STARTED", "INCOMPLETE", "ACTIVE", "UNPAID", "ENDED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BillingPeriods         respjson.Field
		CollectionSchedule     respjson.Field
		CreatedAt              respjson.Field
		Proration              respjson.Field
		QuantityManagementMode respjson.Field
		QuantitySchedule       respjson.Field
		StartingAt             respjson.Field
		SubscriptionRate       respjson.Field
		ID                     respjson.Field
		BillingCycleConfig     respjson.Field
		CustomCreditTypeID     respjson.Field
		CustomFields           respjson.Field
		Description            respjson.Field
		EndingBefore           respjson.Field
		FiatCreditTypeID       respjson.Field
		Name                   respjson.Field
		PaidQuantity           respjson.Field
		PaymentGateConfig      respjson.Field
		ProductCustomFields    respjson.Field
		SeatConfig             respjson.Field
		Status                 respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2Subscription) RawJSON() string { return r.JSON.raw }
func (r *ContractV2Subscription) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Previous, current, and next billing periods for the subscription.
type ContractV2SubscriptionBillingPeriods struct {
	Current  ContractV2SubscriptionBillingPeriodsCurrent  `json:"current"`
	Next     ContractV2SubscriptionBillingPeriodsNext     `json:"next"`
	Previous ContractV2SubscriptionBillingPeriodsPrevious `json:"previous"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Current     respjson.Field
		Next        respjson.Field
		Previous    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SubscriptionBillingPeriods) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SubscriptionBillingPeriods) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2SubscriptionBillingPeriodsCurrent struct {
	EndingBefore time.Time `json:"ending_before" api:"required" format:"date-time"`
	StartingAt   time.Time `json:"starting_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndingBefore respjson.Field
		StartingAt   respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SubscriptionBillingPeriodsCurrent) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SubscriptionBillingPeriodsCurrent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2SubscriptionBillingPeriodsNext struct {
	EndingBefore time.Time `json:"ending_before" api:"required" format:"date-time"`
	StartingAt   time.Time `json:"starting_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndingBefore respjson.Field
		StartingAt   respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SubscriptionBillingPeriodsNext) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SubscriptionBillingPeriodsNext) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2SubscriptionBillingPeriodsPrevious struct {
	EndingBefore time.Time `json:"ending_before" api:"required" format:"date-time"`
	StartingAt   time.Time `json:"starting_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndingBefore respjson.Field
		StartingAt   respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SubscriptionBillingPeriodsPrevious) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SubscriptionBillingPeriodsPrevious) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2SubscriptionProration struct {
	// Any of "BILL_IMMEDIATELY", "BILL_ON_NEXT_COLLECTION_DATE".
	InvoiceBehavior string                                  `json:"invoice_behavior" api:"required"`
	IsProrated      bool                                    `json:"is_prorated" api:"required"`
	Rounding        ContractV2SubscriptionProrationRounding `json:"rounding"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InvoiceBehavior respjson.Field
		IsProrated      respjson.Field
		Rounding        respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SubscriptionProration) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SubscriptionProration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2SubscriptionProrationRounding struct {
	// Number of decimal places to round to. Applied directly to the stored monetary
	// representation. Negative values round to powers of 10 (e.g., -2 rounds to
	// nearest 100 in the stored unit).
	DecimalPlaces float64 `json:"decimal_places" api:"required"`
	// Any of "HALF_UP", "FLOOR", "CEILING".
	RoundingMethod string `json:"rounding_method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DecimalPlaces  respjson.Field
		RoundingMethod respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SubscriptionProrationRounding) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SubscriptionProrationRounding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2SubscriptionQuantitySchedule struct {
	Quantity     float64   `json:"quantity" api:"required"`
	StartingAt   time.Time `json:"starting_at" api:"required" format:"date-time"`
	EndingBefore time.Time `json:"ending_before" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Quantity     respjson.Field
		StartingAt   respjson.Field
		EndingBefore respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SubscriptionQuantitySchedule) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SubscriptionQuantitySchedule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2SubscriptionSubscriptionRate struct {
	// Any of "MONTHLY", "QUARTERLY", "SEMI_ANNUAL", "ANNUAL", "WEEKLY".
	BillingFrequency string                                        `json:"billing_frequency" api:"required"`
	Product          ContractV2SubscriptionSubscriptionRateProduct `json:"product" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BillingFrequency respjson.Field
		Product          respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SubscriptionSubscriptionRate) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SubscriptionSubscriptionRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2SubscriptionSubscriptionRateProduct struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SubscriptionSubscriptionRateProduct) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SubscriptionSubscriptionRateProduct) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2SubscriptionBillingCycleConfig struct {
	// The date this subscription's billing cycle is anchored to.
	AnchorDate time.Time `json:"anchor_date" api:"required" format:"date-time"`
	// Controls whether this subscription consolidates onto usage invoices or gets its
	// own scheduled invoice.
	//
	// Any of "ON_SCHEDULED_INVOICE", "ON_USAGE_INVOICE".
	InvoicePlacement string `json:"invoice_placement" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AnchorDate       respjson.Field
		InvoicePlacement respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SubscriptionBillingCycleConfig) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SubscriptionBillingCycleConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2SubscriptionPaymentGateConfig struct {
	// Successful Stripe payment gates access to the subscription.
	//
	// Any of "STRIPE".
	PaymentGateType string `json:"payment_gate_type" api:"required"`
	// Determines whether Stripe calculates tax for the payment-gated subscription.
	//
	// Any of "NONE", "STRIPE".
	TaxType string `json:"tax_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PaymentGateType respjson.Field
		TaxType         respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SubscriptionPaymentGateConfig) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SubscriptionPaymentGateConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractV2SubscriptionSeatConfig struct {
	// The property name, sent on usage events, that identifies the seat ID associated
	// with the usage event. For example, the property name might be seat_id or
	// user_id. The property must be set as a group key on billable metrics and a
	// presentation/pricing group key on contract products. This allows linked
	// recurring credits with an allocation per seat to be consumed by only one seat's
	// usage.
	SeatGroupKey string `json:"seat_group_key" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SeatGroupKey respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractV2SubscriptionSeatConfig) RawJSON() string { return r.JSON.raw }
func (r *ContractV2SubscriptionSeatConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendments struct {
	Commits                []Commit                                        `json:"commits" api:"required"`
	CreatedAt              time.Time                                       `json:"created_at" api:"required" format:"date-time"`
	CreatedBy              string                                          `json:"created_by" api:"required"`
	Overrides              []Override                                      `json:"overrides" api:"required"`
	ScheduledCharges       []ScheduledCharge                               `json:"scheduled_charges" api:"required"`
	StartingAt             time.Time                                       `json:"starting_at" api:"required" format:"date-time"`
	Transitions            []ContractWithoutAmendmentsTransition           `json:"transitions" api:"required"`
	UsageStatementSchedule ContractWithoutAmendmentsUsageStatementSchedule `json:"usage_statement_schedule" api:"required"`
	Credits                []Credit                                        `json:"credits"`
	// This field's availability is dependent on your client's
	Discounts    []Discount `json:"discounts"`
	EndingBefore time.Time  `json:"ending_before" format:"date-time"`
	// Either a **parent** configuration with a list of children or a **child**
	// configuration with a single parent.
	HierarchyConfiguration HierarchyConfigurationUnion `json:"hierarchy_configuration"`
	Name                   string                      `json:"name"`
	NetPaymentTermsDays    float64                     `json:"net_payment_terms_days"`
	// This field's availability is dependent on your client's configuration.
	NetsuiteSalesOrderID                 string                               `json:"netsuite_sales_order_id"`
	PrepaidBalanceThresholdConfiguration PrepaidBalanceThresholdConfiguration `json:"prepaid_balance_threshold_configuration"`
	// This field's availability is dependent on your client's configuration.
	ProfessionalServices []ProService                               `json:"professional_services"`
	RateCardID           string                                     `json:"rate_card_id" format:"uuid"`
	RecurringCommits     []ContractWithoutAmendmentsRecurringCommit `json:"recurring_commits"`
	RecurringCredits     []ContractWithoutAmendmentsRecurringCredit `json:"recurring_credits"`
	// This field's availability is dependent on your client's configuration.
	ResellerRoyalties []ContractWithoutAmendmentsResellerRoyalty `json:"reseller_royalties"`
	// This field's availability is dependent on your client's configuration.
	SalesforceOpportunityID string `json:"salesforce_opportunity_id"`
	// Determines which scheduled and commit charges to consolidate onto the Contract's
	// usage invoice. The charge's `timestamp` must match the usage invoice's
	// `ending_before` date for consolidation to occur. This field cannot be modified
	// after a Contract has been created. If this field is omitted, charges will appear
	// on a separate invoice from usage charges.
	//
	// For recurring fixed fees, such as a monthly platform fee, use a
	// [subscription](/guides/pricing-packaging/subscription/provision-your-customer)
	// with `billing_cycle_config.invoice_placement` set to `ON_USAGE_INVOICE` instead
	// of recurring scheduled charges with this field set to `ALL`. Metronome
	// recalculates a subscription's usage invoice line items from the current contract
	// each time it invoices, so the charges stay on the correct usage invoice after
	// contract edits such as end date changes or transitions. Use this field for
	// one-time scheduled charges and commit purchases, which subscriptions can't
	// represent.
	//
	// Any of "ALL".
	ScheduledChargesOnUsageInvoices ContractWithoutAmendmentsScheduledChargesOnUsageInvoices `json:"scheduled_charges_on_usage_invoices"`
	SpendThresholdConfiguration     SpendThresholdConfiguration                              `json:"spend_threshold_configuration"`
	// Spend trackers attached to this contract.
	SpendTrackers []ContractWithoutAmendmentsSpendTracker `json:"spend_trackers"`
	// This field's availability is dependent on your client's configuration.
	TotalContractValue float64                              `json:"total_contract_value"`
	UsageFilter        ContractWithoutAmendmentsUsageFilter `json:"usage_filter"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Commits                              respjson.Field
		CreatedAt                            respjson.Field
		CreatedBy                            respjson.Field
		Overrides                            respjson.Field
		ScheduledCharges                     respjson.Field
		StartingAt                           respjson.Field
		Transitions                          respjson.Field
		UsageStatementSchedule               respjson.Field
		Credits                              respjson.Field
		Discounts                            respjson.Field
		EndingBefore                         respjson.Field
		HierarchyConfiguration               respjson.Field
		Name                                 respjson.Field
		NetPaymentTermsDays                  respjson.Field
		NetsuiteSalesOrderID                 respjson.Field
		PrepaidBalanceThresholdConfiguration respjson.Field
		ProfessionalServices                 respjson.Field
		RateCardID                           respjson.Field
		RecurringCommits                     respjson.Field
		RecurringCredits                     respjson.Field
		ResellerRoyalties                    respjson.Field
		SalesforceOpportunityID              respjson.Field
		ScheduledChargesOnUsageInvoices      respjson.Field
		SpendThresholdConfiguration          respjson.Field
		SpendTrackers                        respjson.Field
		TotalContractValue                   respjson.Field
		UsageFilter                          respjson.Field
		ExtraFields                          map[string]respjson.Field
		raw                                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendments) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendments) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsTransition struct {
	FromContractID string `json:"from_contract_id" api:"required" format:"uuid"`
	ToContractID   string `json:"to_contract_id" api:"required" format:"uuid"`
	// Any of "RENEWAL".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FromContractID respjson.Field
		ToContractID   respjson.Field
		Type           respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsTransition) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsTransition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsUsageStatementSchedule struct {
	// Contract usage statements follow a selected cadence based on this date.
	BillingAnchorDate time.Time `json:"billing_anchor_date" api:"required" format:"date-time"`
	// Any of "MONTHLY", "QUARTERLY", "SEMI_ANNUAL", "ANNUAL", "WEEKLY".
	Frequency string `json:"frequency" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BillingAnchorDate respjson.Field
		Frequency         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsUsageStatementSchedule) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsUsageStatementSchedule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsRecurringCommit struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// The amount of commit to grant.
	AccessAmount ContractWithoutAmendmentsRecurringCommitAccessAmount `json:"access_amount" api:"required"`
	// The date this recurring commit's billing periods are anchored to.
	AnchorDate time.Time `json:"anchor_date" api:"required" format:"date-time"`
	// The amount of time the created commits will be valid for
	CommitDuration ContractWithoutAmendmentsRecurringCommitCommitDuration `json:"commit_duration" api:"required"`
	// Will be passed down to the individual commits
	Priority float64                                         `json:"priority" api:"required"`
	Product  ContractWithoutAmendmentsRecurringCommitProduct `json:"product" api:"required"`
	// Whether the created commits will use the commit rate or list rate
	//
	// Any of "COMMIT_RATE", "LIST_RATE".
	RateType string `json:"rate_type" api:"required"`
	// Determines the start time for the first commit
	StartingAt time.Time `json:"starting_at" api:"required" format:"date-time"`
	// Will be passed down to the individual commits
	ApplicableProductIDs []string `json:"applicable_product_ids" format:"uuid"`
	// Will be passed down to the individual commits
	ApplicableProductTags []string                                         `json:"applicable_product_tags"`
	Contract              ContractWithoutAmendmentsRecurringCommitContract `json:"contract"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields map[string]string `json:"custom_fields"`
	// Will be passed down to the individual commits
	Description string `json:"description"`
	// Determines when the contract will stop creating recurring commits. Optional
	EndingBefore time.Time `json:"ending_before" format:"date-time"`
	// Optional configuration for recurring commit/credit hierarchy access control
	HierarchyConfiguration CommitHierarchyConfiguration `json:"hierarchy_configuration"`
	// The amount the customer should be billed for the commit. Not required.
	InvoiceAmount ContractWithoutAmendmentsRecurringCommitInvoiceAmount `json:"invoice_amount"`
	// Displayed on invoices. Will be passed through to the individual commits
	Name string `json:"name"`
	// Will be passed down to the individual commits
	NetsuiteSalesOrderID string `json:"netsuite_sales_order_id"`
	// Determines whether the first and last commit will be prorated. If not provided,
	// the default is FIRST_AND_LAST (i.e. prorate both the first and last commits).
	//
	// Any of "NONE", "FIRST", "LAST", "FIRST_AND_LAST".
	Proration string `json:"proration"`
	// Rounding configuration for prorated recurring commit amounts.
	ProrationRounding ContractWithoutAmendmentsRecurringCommitProrationRounding `json:"proration_rounding" api:"nullable"`
	// The frequency at which the recurring commits will be created. If not provided: -
	// The commits will be created on the usage invoice frequency. If provided: - The
	// period defined in the duration will correspond to this frequency. - Commits will
	// be created aligned with the recurring commit's starting_at rather than the usage
	// invoice dates. - Daily recurring commits have a limit of one per contract, and
	// are unable to be created with seat-based subscriptions
	//
	// Any of "MONTHLY", "QUARTERLY", "SEMI_ANNUAL", "ANNUAL", "WEEKLY", "DAILY".
	RecurrenceFrequency string `json:"recurrence_frequency"`
	// Will be passed down to the individual commits. This controls how much of an
	// individual unexpired commit will roll over upon contract transition. Must be
	// between 0 and 1.
	RolloverFraction float64 `json:"rollover_fraction"`
	// List of filters that determine what kind of customer usage draws down a commit
	// or credit. A customer's usage needs to meet the condition of at least one of the
	// specifiers to contribute to a commit's or credit's drawdown.
	Specifiers []CommitSpecifier `json:"specifiers"`
	// Attach a subscription to the recurring commit/credit.
	SubscriptionConfig RecurringCommitSubscriptionConfig `json:"subscription_config"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		AccessAmount           respjson.Field
		AnchorDate             respjson.Field
		CommitDuration         respjson.Field
		Priority               respjson.Field
		Product                respjson.Field
		RateType               respjson.Field
		StartingAt             respjson.Field
		ApplicableProductIDs   respjson.Field
		ApplicableProductTags  respjson.Field
		Contract               respjson.Field
		CustomFields           respjson.Field
		Description            respjson.Field
		EndingBefore           respjson.Field
		HierarchyConfiguration respjson.Field
		InvoiceAmount          respjson.Field
		Name                   respjson.Field
		NetsuiteSalesOrderID   respjson.Field
		Proration              respjson.Field
		ProrationRounding      respjson.Field
		RecurrenceFrequency    respjson.Field
		RolloverFraction       respjson.Field
		Specifiers             respjson.Field
		SubscriptionConfig     respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCommit) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsRecurringCommit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The amount of commit to grant.
type ContractWithoutAmendmentsRecurringCommitAccessAmount struct {
	// This ID identifies the credit type for the access amount. Quantity-based
	// recurring commits and credits return the null credit type UUID.
	CreditTypeID string  `json:"credit_type_id" api:"required" format:"uuid"`
	UnitPrice    float64 `json:"unit_price" api:"required"`
	// Indicates how the balance of child commits is drawn down. `SPEND` deducts the
	// dollar cost of usage. `QUANTITY` deducts the number of units used.
	//
	// Any of "SPEND", "QUANTITY".
	AccessType string  `json:"access_type"`
	Quantity   float64 `json:"quantity"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditTypeID respjson.Field
		UnitPrice    respjson.Field
		AccessType   respjson.Field
		Quantity     respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCommitAccessAmount) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsRecurringCommitAccessAmount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The amount of time the created commits will be valid for
type ContractWithoutAmendmentsRecurringCommitCommitDuration struct {
	Value float64 `json:"value" api:"required"`
	// Any of "PERIODS".
	Unit string `json:"unit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Value       respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCommitCommitDuration) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsRecurringCommitCommitDuration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsRecurringCommitProduct struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCommitProduct) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsRecurringCommitProduct) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsRecurringCommitContract struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCommitContract) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsRecurringCommitContract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The amount the customer should be billed for the commit. Not required.
type ContractWithoutAmendmentsRecurringCommitInvoiceAmount struct {
	CreditTypeID string  `json:"credit_type_id" api:"required" format:"uuid"`
	Quantity     float64 `json:"quantity" api:"required"`
	UnitPrice    float64 `json:"unit_price" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditTypeID respjson.Field
		Quantity     respjson.Field
		UnitPrice    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCommitInvoiceAmount) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsRecurringCommitInvoiceAmount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Rounding configuration for prorated recurring commit amounts.
type ContractWithoutAmendmentsRecurringCommitProrationRounding struct {
	Access  ContractWithoutAmendmentsRecurringCommitProrationRoundingAccess  `json:"access"`
	Invoice ContractWithoutAmendmentsRecurringCommitProrationRoundingInvoice `json:"invoice"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Access      respjson.Field
		Invoice     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCommitProrationRounding) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractWithoutAmendmentsRecurringCommitProrationRounding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsRecurringCommitProrationRoundingAccess struct {
	// Number of decimal places to round to. Applied directly to the stored monetary
	// representation. Negative values round to powers of 10 (e.g., -2 rounds to
	// nearest 100 in the stored unit. For USD, this means rounding to the nearest
	// dollar).
	DecimalPlaces float64 `json:"decimal_places" api:"required"`
	// Any of "HALF_UP", "FLOOR", "CEILING".
	RoundingMethod string `json:"rounding_method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DecimalPlaces  respjson.Field
		RoundingMethod respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCommitProrationRoundingAccess) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractWithoutAmendmentsRecurringCommitProrationRoundingAccess) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsRecurringCommitProrationRoundingInvoice struct {
	// Number of decimal places to round to. Applied directly to the stored monetary
	// representation. Negative values round to powers of 10 (e.g., -2 rounds to
	// nearest 100 in the stored unit. For USD, this means rounding to the nearest
	// dollar).
	DecimalPlaces float64 `json:"decimal_places" api:"required"`
	// Any of "HALF_UP", "FLOOR", "CEILING".
	RoundingMethod string `json:"rounding_method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DecimalPlaces  respjson.Field
		RoundingMethod respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCommitProrationRoundingInvoice) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractWithoutAmendmentsRecurringCommitProrationRoundingInvoice) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsRecurringCredit struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// The amount of commit to grant.
	AccessAmount ContractWithoutAmendmentsRecurringCreditAccessAmount `json:"access_amount" api:"required"`
	// The date this recurring commit's billing periods are anchored to.
	AnchorDate time.Time `json:"anchor_date" api:"required" format:"date-time"`
	// The amount of time the created commits will be valid for
	CommitDuration ContractWithoutAmendmentsRecurringCreditCommitDuration `json:"commit_duration" api:"required"`
	// Will be passed down to the individual commits
	Priority float64                                         `json:"priority" api:"required"`
	Product  ContractWithoutAmendmentsRecurringCreditProduct `json:"product" api:"required"`
	// Whether the created commits will use the commit rate or list rate
	//
	// Any of "COMMIT_RATE", "LIST_RATE".
	RateType string `json:"rate_type" api:"required"`
	// Determines the start time for the first commit
	StartingAt time.Time `json:"starting_at" api:"required" format:"date-time"`
	// Will be passed down to the individual commits
	ApplicableProductIDs []string `json:"applicable_product_ids" format:"uuid"`
	// Will be passed down to the individual commits
	ApplicableProductTags []string                                         `json:"applicable_product_tags"`
	Contract              ContractWithoutAmendmentsRecurringCreditContract `json:"contract"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields map[string]string `json:"custom_fields"`
	// Will be passed down to the individual commits
	Description string `json:"description"`
	// Determines when the contract will stop creating recurring commits. Optional
	EndingBefore time.Time `json:"ending_before" format:"date-time"`
	// Optional configuration for recurring commit/credit hierarchy access control
	HierarchyConfiguration CommitHierarchyConfiguration `json:"hierarchy_configuration"`
	// Displayed on invoices. Will be passed through to the individual commits
	Name string `json:"name"`
	// Will be passed down to the individual commits
	NetsuiteSalesOrderID string `json:"netsuite_sales_order_id"`
	// Determines whether the first and last commit will be prorated. If not provided,
	// the default is FIRST_AND_LAST (i.e. prorate both the first and last commits).
	//
	// Any of "NONE", "FIRST", "LAST", "FIRST_AND_LAST".
	Proration string `json:"proration"`
	// Rounding configuration for prorated recurring credit amounts.
	ProrationRounding ContractWithoutAmendmentsRecurringCreditProrationRounding `json:"proration_rounding" api:"nullable"`
	// The frequency at which the recurring commits will be created. If not provided: -
	// The commits will be created on the usage invoice frequency. If provided: - The
	// period defined in the duration will correspond to this frequency. - Commits will
	// be created aligned with the recurring commit's starting_at rather than the usage
	// invoice dates. - Daily recurring commits have a limit of one per contract, and
	// are unable to be created with seat-based subscriptions
	//
	// Any of "MONTHLY", "QUARTERLY", "SEMI_ANNUAL", "ANNUAL", "WEEKLY", "DAILY".
	RecurrenceFrequency string `json:"recurrence_frequency"`
	// Will be passed down to the individual commits. This controls how much of an
	// individual unexpired commit will roll over upon contract transition. Must be
	// between 0 and 1.
	RolloverFraction float64 `json:"rollover_fraction"`
	// List of filters that determine what kind of customer usage draws down a commit
	// or credit. A customer's usage needs to meet the condition of at least one of the
	// specifiers to contribute to a commit's or credit's drawdown.
	Specifiers []CommitSpecifier `json:"specifiers"`
	// Attach a subscription to the recurring commit/credit.
	SubscriptionConfig RecurringCommitSubscriptionConfig `json:"subscription_config"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		AccessAmount           respjson.Field
		AnchorDate             respjson.Field
		CommitDuration         respjson.Field
		Priority               respjson.Field
		Product                respjson.Field
		RateType               respjson.Field
		StartingAt             respjson.Field
		ApplicableProductIDs   respjson.Field
		ApplicableProductTags  respjson.Field
		Contract               respjson.Field
		CustomFields           respjson.Field
		Description            respjson.Field
		EndingBefore           respjson.Field
		HierarchyConfiguration respjson.Field
		Name                   respjson.Field
		NetsuiteSalesOrderID   respjson.Field
		Proration              respjson.Field
		ProrationRounding      respjson.Field
		RecurrenceFrequency    respjson.Field
		RolloverFraction       respjson.Field
		Specifiers             respjson.Field
		SubscriptionConfig     respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCredit) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsRecurringCredit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The amount of commit to grant.
type ContractWithoutAmendmentsRecurringCreditAccessAmount struct {
	// This ID identifies the credit type for the access amount. Quantity-based
	// recurring commits and credits return the null credit type UUID.
	CreditTypeID string  `json:"credit_type_id" api:"required" format:"uuid"`
	UnitPrice    float64 `json:"unit_price" api:"required"`
	// Indicates how the balance of child commits is drawn down. `SPEND` deducts the
	// dollar cost of usage. `QUANTITY` deducts the number of units used.
	//
	// Any of "SPEND", "QUANTITY".
	AccessType string  `json:"access_type"`
	Quantity   float64 `json:"quantity"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditTypeID respjson.Field
		UnitPrice    respjson.Field
		AccessType   respjson.Field
		Quantity     respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCreditAccessAmount) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsRecurringCreditAccessAmount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The amount of time the created commits will be valid for
type ContractWithoutAmendmentsRecurringCreditCommitDuration struct {
	Value float64 `json:"value" api:"required"`
	// Any of "PERIODS".
	Unit string `json:"unit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Value       respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCreditCommitDuration) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsRecurringCreditCommitDuration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsRecurringCreditProduct struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCreditProduct) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsRecurringCreditProduct) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsRecurringCreditContract struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCreditContract) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsRecurringCreditContract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Rounding configuration for prorated recurring credit amounts.
type ContractWithoutAmendmentsRecurringCreditProrationRounding struct {
	Access ContractWithoutAmendmentsRecurringCreditProrationRoundingAccess `json:"access"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Access      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCreditProrationRounding) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractWithoutAmendmentsRecurringCreditProrationRounding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsRecurringCreditProrationRoundingAccess struct {
	// Number of decimal places to round to. Applied directly to the stored monetary
	// representation. Negative values round to powers of 10 (e.g., -2 rounds to
	// nearest 100 in the stored unit. For USD, this means rounding to the nearest
	// dollar).
	DecimalPlaces float64 `json:"decimal_places" api:"required"`
	// Any of "HALF_UP", "FLOOR", "CEILING".
	RoundingMethod string `json:"rounding_method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DecimalPlaces  respjson.Field
		RoundingMethod respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsRecurringCreditProrationRoundingAccess) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractWithoutAmendmentsRecurringCreditProrationRoundingAccess) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsResellerRoyalty struct {
	Fraction           float64 `json:"fraction" api:"required"`
	NetsuiteResellerID string  `json:"netsuite_reseller_id" api:"required"`
	// Any of "AWS", "AWS_PRO_SERVICE", "GCP", "GCP_PRO_SERVICE".
	ResellerType          string    `json:"reseller_type" api:"required"`
	StartingAt            time.Time `json:"starting_at" api:"required" format:"date-time"`
	ApplicableProductIDs  []string  `json:"applicable_product_ids"`
	ApplicableProductTags []string  `json:"applicable_product_tags"`
	AwsAccountNumber      string    `json:"aws_account_number"`
	AwsOfferID            string    `json:"aws_offer_id"`
	AwsPayerReferenceID   string    `json:"aws_payer_reference_id"`
	EndingBefore          time.Time `json:"ending_before" format:"date-time"`
	GcpAccountID          string    `json:"gcp_account_id"`
	GcpOfferID            string    `json:"gcp_offer_id"`
	ResellerContractValue float64   `json:"reseller_contract_value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Fraction              respjson.Field
		NetsuiteResellerID    respjson.Field
		ResellerType          respjson.Field
		StartingAt            respjson.Field
		ApplicableProductIDs  respjson.Field
		ApplicableProductTags respjson.Field
		AwsAccountNumber      respjson.Field
		AwsOfferID            respjson.Field
		AwsPayerReferenceID   respjson.Field
		EndingBefore          respjson.Field
		GcpAccountID          respjson.Field
		GcpOfferID            respjson.Field
		ResellerContractValue respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsResellerRoyalty) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsResellerRoyalty) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Determines which scheduled and commit charges to consolidate onto the Contract's
// usage invoice. The charge's `timestamp` must match the usage invoice's
// `ending_before` date for consolidation to occur. This field cannot be modified
// after a Contract has been created. If this field is omitted, charges will appear
// on a separate invoice from usage charges.
//
// For recurring fixed fees, such as a monthly platform fee, use a
// [subscription](/guides/pricing-packaging/subscription/provision-your-customer)
// with `billing_cycle_config.invoice_placement` set to `ON_USAGE_INVOICE` instead
// of recurring scheduled charges with this field set to `ALL`. Metronome
// recalculates a subscription's usage invoice line items from the current contract
// each time it invoices, so the charges stay on the correct usage invoice after
// contract edits such as end date changes or transitions. Use this field for
// one-time scheduled charges and commit purchases, which subscriptions can't
// represent.
type ContractWithoutAmendmentsScheduledChargesOnUsageInvoices string

const (
	ContractWithoutAmendmentsScheduledChargesOnUsageInvoicesAll ContractWithoutAmendmentsScheduledChargesOnUsageInvoices = "ALL"
)

type ContractWithoutAmendmentsSpendTracker struct {
	// Human-readable identifier, unique per contract.
	Alias                     string                                                          `json:"alias" api:"required"`
	ApplicableSpendSpecifiers []ContractWithoutAmendmentsSpendTrackerApplicableSpendSpecifier `json:"applicable_spend_specifiers" api:"required"`
	CreditTypeID              string                                                          `json:"credit_type_id" api:"required" format:"uuid"`
	// Any of "BILLING_PERIOD".
	ResetFrequency   string                                                `json:"reset_frequency" api:"required"`
	AccumulatedSpend ContractWithoutAmendmentsSpendTrackerAccumulatedSpend `json:"accumulated_spend"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Alias                     respjson.Field
		ApplicableSpendSpecifiers respjson.Field
		CreditTypeID              respjson.Field
		ResetFrequency            respjson.Field
		AccumulatedSpend          respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsSpendTracker) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsSpendTracker) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsSpendTrackerApplicableSpendSpecifier struct {
	// Any of "THRESHOLD_RECHARGE", "MANUAL".
	Sources []string `json:"sources" api:"required"`
	// Any of "COMMIT_PURCHASE".
	SpendType string `json:"spend_type" api:"required"`
	// Any of "ANY", "DISCOUNTED_ONLY", "UNDISCOUNTED_ONLY".
	Discounted string `json:"discounted"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Sources     respjson.Field
		SpendType   respjson.Field
		Discounted  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsSpendTrackerApplicableSpendSpecifier) RawJSON() string {
	return r.JSON.raw
}
func (r *ContractWithoutAmendmentsSpendTrackerApplicableSpendSpecifier) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsSpendTrackerAccumulatedSpend struct {
	Amount             float64   `json:"amount" api:"required"`
	PeriodEndingBefore time.Time `json:"period_ending_before" api:"required" format:"date-time"`
	PeriodStartingAt   time.Time `json:"period_starting_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount             respjson.Field
		PeriodEndingBefore respjson.Field
		PeriodStartingAt   respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsSpendTrackerAccumulatedSpend) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsSpendTrackerAccumulatedSpend) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsUsageFilter struct {
	Current BaseUsageFilter                              `json:"current" api:"required"`
	Initial BaseUsageFilter                              `json:"initial" api:"required"`
	Updates []ContractWithoutAmendmentsUsageFilterUpdate `json:"updates" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Current     respjson.Field
		Initial     respjson.Field
		Updates     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsUsageFilter) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsUsageFilter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContractWithoutAmendmentsUsageFilterUpdate struct {
	GroupKey    string    `json:"group_key" api:"required"`
	GroupValues []string  `json:"group_values" api:"required"`
	StartingAt  time.Time `json:"starting_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		GroupKey    respjson.Field
		GroupValues respjson.Field
		StartingAt  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContractWithoutAmendmentsUsageFilterUpdate) RawJSON() string { return r.JSON.raw }
func (r *ContractWithoutAmendmentsUsageFilterUpdate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Credit struct {
	ID      string        `json:"id" api:"required" format:"uuid"`
	Product CreditProduct `json:"product" api:"required"`
	// Any of "CREDIT".
	Type CreditType `json:"type" api:"required"`
	// The schedule that the customer will gain access to the credits.
	AccessSchedule        ScheduleDuration `json:"access_schedule"`
	ApplicableContractIDs []string         `json:"applicable_contract_ids" format:"uuid"`
	ApplicableProductIDs  []string         `json:"applicable_product_ids" format:"uuid"`
	ApplicableProductTags []string         `json:"applicable_product_tags"`
	// The current balance of the credit or commit. This balance reflects the amount of
	// credit or commit that the customer has access to use at this moment - thus,
	// expired and upcoming credit or commit segments contribute 0 to the balance. The
	// balance will match the sum of all ledger entries with the exception of the case
	// where the sum of negative manual ledger entries exceeds the positive amount
	// remaining on the credit or commit - in that case, the balance will be 0. All
	// manual ledger entries associated with active credit or commit segments are
	// included in the balance, including future-dated manual ledger entries.
	Balance  float64        `json:"balance"`
	Contract CreditContract `json:"contract"`
	// Timestamp of when the credit was created.
	//
	//   - Recurring credit: latter of credit service period date and parent credit start
	//     date
	//   - Rollover credit: when the new contract started
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// The actor who created this credit. Omitted for system-generated credits such as
	// recurring credits.
	CreatedBy string `json:"created_by"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields map[string]string `json:"custom_fields"`
	Description  string            `json:"description"`
	// Optional configuration for credit hierarchy access control
	HierarchyConfiguration CommitHierarchyConfiguration `json:"hierarchy_configuration"`
	// A list of ordered events that impact the balance of a credit. For example, an
	// invoice deduction or an expiration.
	Ledger []CreditLedgerUnion `json:"ledger"`
	Name   string              `json:"name"`
	// This field's availability is dependent on your client's configuration.
	NetsuiteSalesOrderID string `json:"netsuite_sales_order_id"`
	// If multiple credits or commits are applicable, the one with the lower priority
	// will apply first.
	Priority float64 `json:"priority"`
	// Any of "COMMIT_RATE", "LIST_RATE".
	RateType CreditRateType `json:"rate_type"`
	// The ID of the recurring credit that this credit was generated from, if
	// applicable.
	RecurringCreditID string               `json:"recurring_credit_id" format:"uuid"`
	RolledOverFrom    CreditRolledOverFrom `json:"rolled_over_from"`
	// This field's availability is dependent on your client's configuration.
	SalesforceOpportunityID string `json:"salesforce_opportunity_id"`
	// List of filters that determine what kind of customer usage draws down a commit
	// or credit. A customer's usage needs to meet the condition of at least one of the
	// specifiers to contribute to a commit's or credit's drawdown.
	Specifiers []CommitSpecifier `json:"specifiers"`
	// The subscription configuration for this credit, if it was generated from a
	// recurring credit with a subscription attached.
	SubscriptionConfig CreditSubscriptionConfig `json:"subscription_config"`
	// Prevents the creation of duplicates. If a request to create a commit or credit
	// is made with a uniqueness key that was previously used to create a commit or
	// credit, a new record will not be created and the request will fail with a 409
	// error.
	UniquenessKey string `json:"uniqueness_key"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		Product                 respjson.Field
		Type                    respjson.Field
		AccessSchedule          respjson.Field
		ApplicableContractIDs   respjson.Field
		ApplicableProductIDs    respjson.Field
		ApplicableProductTags   respjson.Field
		Balance                 respjson.Field
		Contract                respjson.Field
		CreatedAt               respjson.Field
		CreatedBy               respjson.Field
		CustomFields            respjson.Field
		Description             respjson.Field
		HierarchyConfiguration  respjson.Field
		Ledger                  respjson.Field
		Name                    respjson.Field
		NetsuiteSalesOrderID    respjson.Field
		Priority                respjson.Field
		RateType                respjson.Field
		RecurringCreditID       respjson.Field
		RolledOverFrom          respjson.Field
		SalesforceOpportunityID respjson.Field
		Specifiers              respjson.Field
		SubscriptionConfig      respjson.Field
		UniquenessKey           respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Credit) RawJSON() string { return r.JSON.raw }
func (r *Credit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditProduct struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditProduct) RawJSON() string { return r.JSON.raw }
func (r *CreditProduct) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditType string

const (
	CreditTypeCredit CreditType = "CREDIT"
)

type CreditContract struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditContract) RawJSON() string { return r.JSON.raw }
func (r *CreditContract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CreditLedgerUnion contains all possible properties and values from
// [CreditLedgerCreditSegmentStartLedgerEntry],
// [CreditLedgerCreditAutomatedInvoiceDeductionLedgerEntry],
// [CreditLedgerCreditExpirationLedgerEntry],
// [CreditLedgerCreditCanceledLedgerEntry],
// [CreditLedgerCreditCreditedLedgerEntry], [CreditLedgerCreditManualLedgerEntry],
// [CreditLedgerCreditSeatBasedAdjustmentLedgerEntry],
// [CreditLedgerCreditRolloverLedgerEntry].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type CreditLedgerUnion struct {
	Amount     float64   `json:"amount"`
	SegmentID  string    `json:"segment_id"`
	Timestamp  time.Time `json:"timestamp"`
	Type       string    `json:"type"`
	InvoiceID  string    `json:"invoice_id"`
	ContractID string    `json:"contract_id"`
	// This field is from variant [CreditLedgerCreditManualLedgerEntry].
	Reason string `json:"reason"`
	// This field is from variant [CreditLedgerCreditRolloverLedgerEntry].
	NewContractID string `json:"new_contract_id"`
	JSON          struct {
		Amount        respjson.Field
		SegmentID     respjson.Field
		Timestamp     respjson.Field
		Type          respjson.Field
		InvoiceID     respjson.Field
		ContractID    respjson.Field
		Reason        respjson.Field
		NewContractID respjson.Field
		raw           string
	} `json:"-"`
}

func (u CreditLedgerUnion) AsCreditLedgerCreditSegmentStartLedgerEntry() (v CreditLedgerCreditSegmentStartLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CreditLedgerUnion) AsCreditLedgerCreditAutomatedInvoiceDeductionLedgerEntry() (v CreditLedgerCreditAutomatedInvoiceDeductionLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CreditLedgerUnion) AsCreditLedgerCreditExpirationLedgerEntry() (v CreditLedgerCreditExpirationLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CreditLedgerUnion) AsCreditLedgerCreditCanceledLedgerEntry() (v CreditLedgerCreditCanceledLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CreditLedgerUnion) AsCreditLedgerCreditCreditedLedgerEntry() (v CreditLedgerCreditCreditedLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CreditLedgerUnion) AsCreditLedgerCreditManualLedgerEntry() (v CreditLedgerCreditManualLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CreditLedgerUnion) AsCreditLedgerCreditSeatBasedAdjustmentLedgerEntry() (v CreditLedgerCreditSeatBasedAdjustmentLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CreditLedgerUnion) AsCreditLedgerCreditRolloverLedgerEntry() (v CreditLedgerCreditRolloverLedgerEntry) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CreditLedgerUnion) RawJSON() string { return u.JSON.raw }

func (r *CreditLedgerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditLedgerCreditSegmentStartLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_SEGMENT_START".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditLedgerCreditSegmentStartLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CreditLedgerCreditSegmentStartLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditLedgerCreditAutomatedInvoiceDeductionLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_AUTOMATED_INVOICE_DEDUCTION".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditLedgerCreditAutomatedInvoiceDeductionLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CreditLedgerCreditAutomatedInvoiceDeductionLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditLedgerCreditExpirationLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_EXPIRATION".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditLedgerCreditExpirationLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CreditLedgerCreditExpirationLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditLedgerCreditCanceledLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_CANCELED".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditLedgerCreditCanceledLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CreditLedgerCreditCanceledLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditLedgerCreditCreditedLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"required" format:"uuid"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_CREDITED".
	Type       string `json:"type" api:"required"`
	ContractID string `json:"contract_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		InvoiceID   respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ContractID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditLedgerCreditCreditedLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CreditLedgerCreditCreditedLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditLedgerCreditManualLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	Reason    string    `json:"reason" api:"required"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_MANUAL".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Reason      respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditLedgerCreditManualLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CreditLedgerCreditManualLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditLedgerCreditSeatBasedAdjustmentLedgerEntry struct {
	Amount    float64   `json:"amount" api:"required"`
	SegmentID string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_SEAT_BASED_ADJUSTMENT".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		SegmentID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditLedgerCreditSeatBasedAdjustmentLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CreditLedgerCreditSeatBasedAdjustmentLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditLedgerCreditRolloverLedgerEntry struct {
	Amount        float64   `json:"amount" api:"required"`
	NewContractID string    `json:"new_contract_id" api:"required" format:"uuid"`
	SegmentID     string    `json:"segment_id" api:"required" format:"uuid"`
	Timestamp     time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Any of "CREDIT_ROLLOVER".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount        respjson.Field
		NewContractID respjson.Field
		SegmentID     respjson.Field
		Timestamp     respjson.Field
		Type          respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditLedgerCreditRolloverLedgerEntry) RawJSON() string { return r.JSON.raw }
func (r *CreditLedgerCreditRolloverLedgerEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditRateType string

const (
	CreditRateTypeCommitRate CreditRateType = "COMMIT_RATE"
	CreditRateTypeListRate   CreditRateType = "LIST_RATE"
)

type CreditRolledOverFrom struct {
	ContractID string `json:"contract_id" api:"required" format:"uuid"`
	CreditID   string `json:"credit_id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContractID  respjson.Field
		CreditID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditRolledOverFrom) RawJSON() string { return r.JSON.raw }
func (r *CreditRolledOverFrom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The subscription configuration for this credit, if it was generated from a
// recurring credit with a subscription attached.
type CreditSubscriptionConfig struct {
	// Controls when a customer can access this credit when the attached subscription
	// is payment-gated. `BILLING_PERIOD_PAID` releases the credit after payment for
	// its billing period. `INITIAL_BILLING_PERIOD_PAID_ONLY` releases the credit after
	// the first payment.
	//
	// Any of "BILLING_PERIOD_PAID", "INITIAL_BILLING_PERIOD_PAID_ONLY".
	AccessPolicy string `json:"access_policy"`
	// Any of "INDIVIDUAL", "POOLED".
	Allocation              string                                          `json:"allocation"`
	ApplySeatIncreaseConfig CreditSubscriptionConfigApplySeatIncreaseConfig `json:"apply_seat_increase_config"`
	SubscriptionID          string                                          `json:"subscription_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AccessPolicy            respjson.Field
		Allocation              respjson.Field
		ApplySeatIncreaseConfig respjson.Field
		SubscriptionID          respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditSubscriptionConfig) RawJSON() string { return r.JSON.raw }
func (r *CreditSubscriptionConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditSubscriptionConfigApplySeatIncreaseConfig struct {
	// Indicates whether a mid-period seat increase should be prorated.
	IsProrated bool `json:"is_prorated" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IsProrated  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditSubscriptionConfigApplySeatIncreaseConfig) RawJSON() string { return r.JSON.raw }
func (r *CreditSubscriptionConfigApplySeatIncreaseConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditTypeData struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditTypeData) RawJSON() string { return r.JSON.raw }
func (r *CreditTypeData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Discount struct {
	ID       string              `json:"id" api:"required" format:"uuid"`
	Product  DiscountProduct     `json:"product" api:"required"`
	Schedule SchedulePointInTime `json:"schedule" api:"required"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields map[string]string `json:"custom_fields"`
	Name         string            `json:"name"`
	// This field's availability is dependent on your client's configuration.
	NetsuiteSalesOrderID string `json:"netsuite_sales_order_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		Product              respjson.Field
		Schedule             respjson.Field
		CustomFields         respjson.Field
		Name                 respjson.Field
		NetsuiteSalesOrderID respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Discount) RawJSON() string { return r.JSON.raw }
func (r *Discount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DiscountProduct struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DiscountProduct) RawJSON() string { return r.JSON.raw }
func (r *DiscountProduct) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An optional filtering rule to match the 'event_type' property of an event.
type EventTypeFilter struct {
	// A list of event types that are explicitly included in the billable metric. If
	// specified, only events of these types will match the billable metric. Must be
	// non-empty if present.
	InValues []string `json:"in_values"`
	// A list of event types that are explicitly excluded from the billable metric. If
	// specified, events of these types will not match the billable metric. Must be
	// non-empty if present.
	NotInValues []string `json:"not_in_values"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InValues    respjson.Field
		NotInValues respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EventTypeFilter) RawJSON() string { return r.JSON.raw }
func (r *EventTypeFilter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EventTypeFilter to a EventTypeFilterParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EventTypeFilterParam.Overrides()
func (r EventTypeFilter) ToParam() EventTypeFilterParam {
	return param.Override[EventTypeFilterParam](json.RawMessage(r.RawJSON()))
}

// An optional filtering rule to match the 'event_type' property of an event.
type EventTypeFilterParam struct {
	// A list of event types that are explicitly included in the billable metric. If
	// specified, only events of these types will match the billable metric. Must be
	// non-empty if present.
	InValues []string `json:"in_values,omitzero"`
	// A list of event types that are explicitly excluded from the billable metric. If
	// specified, events of these types will not match the billable metric. Must be
	// non-empty if present.
	NotInValues []string `json:"not_in_values,omitzero"`
	paramObj
}

func (r EventTypeFilterParam) MarshalJSON() (data []byte, err error) {
	type shadow EventTypeFilterParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EventTypeFilterParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// HierarchyConfigurationUnion contains all possible properties and values from
// [HierarchyConfigurationParentHierarchyConfiguration],
// [HierarchyConfigurationChildHierarchyConfiguration].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type HierarchyConfigurationUnion struct {
	// This field is from variant [HierarchyConfigurationParentHierarchyConfiguration].
	Children []HierarchyConfigurationParentHierarchyConfigurationChild `json:"children"`
	// This field is from variant [HierarchyConfigurationParentHierarchyConfiguration].
	ParentBehavior HierarchyConfigurationParentHierarchyConfigurationParentBehavior `json:"parent_behavior"`
	// This field is from variant [HierarchyConfigurationChildHierarchyConfiguration].
	Parent HierarchyConfigurationChildHierarchyConfigurationParent `json:"parent"`
	// This field is from variant [HierarchyConfigurationChildHierarchyConfiguration].
	Payer string `json:"payer"`
	// This field is from variant [HierarchyConfigurationChildHierarchyConfiguration].
	UsageStatementBehavior string `json:"usage_statement_behavior"`
	JSON                   struct {
		Children               respjson.Field
		ParentBehavior         respjson.Field
		Parent                 respjson.Field
		Payer                  respjson.Field
		UsageStatementBehavior respjson.Field
		raw                    string
	} `json:"-"`
}

func (u HierarchyConfigurationUnion) AsHierarchyConfigurationParentHierarchyConfiguration() (v HierarchyConfigurationParentHierarchyConfiguration) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u HierarchyConfigurationUnion) AsHierarchyConfigurationChildHierarchyConfiguration() (v HierarchyConfigurationChildHierarchyConfiguration) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u HierarchyConfigurationUnion) RawJSON() string { return u.JSON.raw }

func (r *HierarchyConfigurationUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HierarchyConfigurationParentHierarchyConfiguration struct {
	// List of contracts that belong to this parent.
	Children       []HierarchyConfigurationParentHierarchyConfigurationChild        `json:"children" api:"required"`
	ParentBehavior HierarchyConfigurationParentHierarchyConfigurationParentBehavior `json:"parent_behavior"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Children       respjson.Field
		ParentBehavior respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HierarchyConfigurationParentHierarchyConfiguration) RawJSON() string { return r.JSON.raw }
func (r *HierarchyConfigurationParentHierarchyConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HierarchyConfigurationParentHierarchyConfigurationChild struct {
	ContractID string `json:"contract_id" api:"required" format:"uuid"`
	CustomerID string `json:"customer_id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContractID  respjson.Field
		CustomerID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HierarchyConfigurationParentHierarchyConfigurationChild) RawJSON() string { return r.JSON.raw }
func (r *HierarchyConfigurationParentHierarchyConfigurationChild) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HierarchyConfigurationParentHierarchyConfigurationParentBehavior struct {
	// Indicates the desired behavior of consolidated invoices generated by the parent
	// in a customer hierarchy
	//
	// **CONCATENATE**: Statements on the invoices of child customers will be appended
	// to the consolidated invoice
	//
	// **NONE**: Do not generate consolidated invoices
	//
	// Any of "CONCATENATE", "NONE".
	InvoiceConsolidationType string `json:"invoice_consolidation_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InvoiceConsolidationType respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HierarchyConfigurationParentHierarchyConfigurationParentBehavior) RawJSON() string {
	return r.JSON.raw
}
func (r *HierarchyConfigurationParentHierarchyConfigurationParentBehavior) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HierarchyConfigurationChildHierarchyConfiguration struct {
	// The single parent contract/customer for this child.
	Parent HierarchyConfigurationChildHierarchyConfigurationParent `json:"parent" api:"required"`
	// Indicates which customer should pay for the child's invoice charges
	//
	// **SELF**: The child pays for its own invoice charges
	//
	// **PARENT**: The parent pays for the child's invoice charges
	//
	// Any of "SELF", "PARENT".
	Payer string `json:"payer"`
	// Indicates the behavior of the child's invoice statements on the parent's
	// invoices.
	//
	// **CONSOLIDATE**: Child's invoice statements will be added to parent's
	// consolidated invoices
	//
	// **SEPARATE**: Child's invoice statements will appear not appear on parent's
	// consolidated invoices
	//
	// Any of "CONSOLIDATE", "SEPARATE".
	UsageStatementBehavior string `json:"usage_statement_behavior"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Parent                 respjson.Field
		Payer                  respjson.Field
		UsageStatementBehavior respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HierarchyConfigurationChildHierarchyConfiguration) RawJSON() string { return r.JSON.raw }
func (r *HierarchyConfigurationChildHierarchyConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The single parent contract/customer for this child.
type HierarchyConfigurationChildHierarchyConfigurationParent struct {
	ContractID string `json:"contract_id" api:"required" format:"uuid"`
	CustomerID string `json:"customer_id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContractID  respjson.Field
		CustomerID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HierarchyConfigurationChildHierarchyConfigurationParent) RawJSON() string { return r.JSON.raw }
func (r *HierarchyConfigurationChildHierarchyConfigurationParent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ID struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ID) RawJSON() string { return r.JSON.raw }
func (r *ID) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this ID to a IDParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// IDParam.Overrides()
func (r ID) ToParam() IDParam {
	return param.Override[IDParam](json.RawMessage(r.RawJSON()))
}

// The property ID is required.
type IDParam struct {
	ID string `json:"id" api:"required" format:"uuid"`
	paramObj
}

func (r IDParam) MarshalJSON() (data []byte, err error) {
	type shadow IDParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IDParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Override struct {
	ID                    string         `json:"id" api:"required" format:"uuid"`
	CreatedAt             time.Time      `json:"created_at" api:"required" format:"date-time"`
	StartingAt            time.Time      `json:"starting_at" api:"required" format:"date-time"`
	ApplicableProductTags []string       `json:"applicable_product_tags"`
	CreditType            CreditTypeData `json:"credit_type"`
	EndingBefore          time.Time      `json:"ending_before" format:"date-time"`
	Entitled              bool           `json:"entitled"`
	IsCommitSpecific      bool           `json:"is_commit_specific"`
	// Default proration configuration. Only valid for SUBSCRIPTION rate_type. Must be
	// set to true.
	IsProrated         bool                        `json:"is_prorated"`
	Multiplier         float64                     `json:"multiplier"`
	OverrideSpecifiers []OverrideOverrideSpecifier `json:"override_specifiers"`
	OverrideTiers      []OverrideTier              `json:"override_tiers"`
	OverwriteRate      OverwriteRate               `json:"overwrite_rate"`
	// Default price. For FLAT rate_type, this must be >=0. For PERCENTAGE rate_type,
	// this is a decimal fraction, e.g. use 0.1 for 10%; this must be >=0 and <=1.
	Price    float64         `json:"price"`
	Priority float64         `json:"priority"`
	Product  OverrideProduct `json:"product"`
	// Default quantity. For SUBSCRIPTION rate_type, this must be >=0.
	Quantity float64 `json:"quantity"`
	// Any of "FLAT", "PERCENTAGE", "SUBSCRIPTION", "TIERED", "TIERED_PERCENTAGE",
	// "CUSTOM".
	RateType OverrideRateType `json:"rate_type"`
	// Any of "COMMIT_RATE", "LIST_RATE".
	Target OverrideTarget `json:"target"`
	// Only set for TIERED rate_type.
	Tiers []Tier `json:"tiers"`
	// Any of "OVERWRITE", "MULTIPLIER", "TIERED".
	Type OverrideType `json:"type"`
	// Only set for CUSTOM rate_type. This field is interpreted by custom rate
	// processors.
	Value map[string]any `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		CreatedAt             respjson.Field
		StartingAt            respjson.Field
		ApplicableProductTags respjson.Field
		CreditType            respjson.Field
		EndingBefore          respjson.Field
		Entitled              respjson.Field
		IsCommitSpecific      respjson.Field
		IsProrated            respjson.Field
		Multiplier            respjson.Field
		OverrideSpecifiers    respjson.Field
		OverrideTiers         respjson.Field
		OverwriteRate         respjson.Field
		Price                 respjson.Field
		Priority              respjson.Field
		Product               respjson.Field
		Quantity              respjson.Field
		RateType              respjson.Field
		Target                respjson.Field
		Tiers                 respjson.Field
		Type                  respjson.Field
		Value                 respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Override) RawJSON() string { return r.JSON.raw }
func (r *Override) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OverrideOverrideSpecifier struct {
	AnyCommitOrCreditIDs []string `json:"any_commit_or_credit_ids"`
	// Any of "MONTHLY", "QUARTERLY", "SEMI_ANNUAL", "ANNUAL", "WEEKLY".
	BillingFrequency        string            `json:"billing_frequency"`
	CommitIDs               []string          `json:"commit_ids"`
	PresentationGroupValues map[string]string `json:"presentation_group_values"`
	PricingGroupValues      map[string]string `json:"pricing_group_values"`
	ProductID               string            `json:"product_id" format:"uuid"`
	ProductTags             []string          `json:"product_tags"`
	RecurringCommitIDs      []string          `json:"recurring_commit_ids"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AnyCommitOrCreditIDs    respjson.Field
		BillingFrequency        respjson.Field
		CommitIDs               respjson.Field
		PresentationGroupValues respjson.Field
		PricingGroupValues      respjson.Field
		ProductID               respjson.Field
		ProductTags             respjson.Field
		RecurringCommitIDs      respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OverrideOverrideSpecifier) RawJSON() string { return r.JSON.raw }
func (r *OverrideOverrideSpecifier) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OverrideProduct struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OverrideProduct) RawJSON() string { return r.JSON.raw }
func (r *OverrideProduct) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OverrideRateType string

const (
	OverrideRateTypeFlat             OverrideRateType = "FLAT"
	OverrideRateTypePercentage       OverrideRateType = "PERCENTAGE"
	OverrideRateTypeSubscription     OverrideRateType = "SUBSCRIPTION"
	OverrideRateTypeTiered           OverrideRateType = "TIERED"
	OverrideRateTypeTieredPercentage OverrideRateType = "TIERED_PERCENTAGE"
	OverrideRateTypeCustom           OverrideRateType = "CUSTOM"
)

type OverrideTarget string

const (
	OverrideTargetCommitRate OverrideTarget = "COMMIT_RATE"
	OverrideTargetListRate   OverrideTarget = "LIST_RATE"
)

type OverrideType string

const (
	OverrideTypeOverwrite  OverrideType = "OVERWRITE"
	OverrideTypeMultiplier OverrideType = "MULTIPLIER"
	OverrideTypeTiered     OverrideType = "TIERED"
)

type OverrideTier struct {
	Multiplier float64 `json:"multiplier" api:"required"`
	Size       float64 `json:"size"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Multiplier  respjson.Field
		Size        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OverrideTier) RawJSON() string { return r.JSON.raw }
func (r *OverrideTier) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OverwriteRate struct {
	// Any of "FLAT", "PERCENTAGE", "SUBSCRIPTION", "TIERED", "TIERED_PERCENTAGE",
	// "CUSTOM".
	RateType   OverwriteRateRateType `json:"rate_type" api:"required"`
	CreditType CreditTypeData        `json:"credit_type"`
	// Only set for CUSTOM rate_type. This field is interpreted by custom rate
	// processors.
	CustomRate map[string]any `json:"custom_rate"`
	// Default proration configuration. Only valid for SUBSCRIPTION rate_type. Must be
	// set to true.
	IsProrated bool `json:"is_prorated"`
	// Default price. For FLAT rate_type, this must be >=0. For PERCENTAGE rate_type,
	// this is a decimal fraction, e.g. use 0.1 for 10%; this must be >=0 and <=1.
	Price float64 `json:"price"`
	// Default quantity. For SUBSCRIPTION rate_type, this must be >=0.
	Quantity float64 `json:"quantity"`
	// Only set for TIERED rate_type.
	Tiers []Tier `json:"tiers"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RateType    respjson.Field
		CreditType  respjson.Field
		CustomRate  respjson.Field
		IsProrated  respjson.Field
		Price       respjson.Field
		Quantity    respjson.Field
		Tiers       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OverwriteRate) RawJSON() string { return r.JSON.raw }
func (r *OverwriteRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OverwriteRateRateType string

const (
	OverwriteRateRateTypeFlat             OverwriteRateRateType = "FLAT"
	OverwriteRateRateTypePercentage       OverwriteRateRateType = "PERCENTAGE"
	OverwriteRateRateTypeSubscription     OverwriteRateRateType = "SUBSCRIPTION"
	OverwriteRateRateTypeTiered           OverwriteRateRateType = "TIERED"
	OverwriteRateRateTypeTieredPercentage OverwriteRateRateType = "TIERED_PERCENTAGE"
	OverwriteRateRateTypeCustom           OverwriteRateRateType = "CUSTOM"
)

type PaymentGateConfig struct {
	// Gate access to the commit balance based on successful collection of payment.
	// Select STRIPE for Metronome to facilitate payment via Stripe. Select EXTERNAL to
	// facilitate payment using your own payment integration. Select NONE if you do not
	// wish to payment gate the commit balance. With NONE, Metronome still finalizes
	// the commit's invoice and sends it to the contract's billing provider.
	//
	// Any of "NONE", "STRIPE", "EXTERNAL".
	PaymentGateType PaymentGateConfigPaymentGateType `json:"payment_gate_type" api:"required"`
	// Only applicable if using PRECALCULATED as your tax type.
	PrecalculatedTaxConfig PaymentGateConfigPrecalculatedTaxConfig `json:"precalculated_tax_config"`
	// Only applicable if using STRIPE as your payment gate type.
	StripeConfig PaymentGateConfigStripeConfig `json:"stripe_config"`
	// Stripe tax is only supported for Stripe payment gateway. Select NONE if you do
	// not wish Metronome to calculate tax on your behalf. Leaving this field blank
	// will default to NONE.
	//
	// Any of "NONE", "STRIPE", "ANROK", "PRECALCULATED".
	TaxType PaymentGateConfigTaxType `json:"tax_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PaymentGateType        respjson.Field
		PrecalculatedTaxConfig respjson.Field
		StripeConfig           respjson.Field
		TaxType                respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentGateConfig) RawJSON() string { return r.JSON.raw }
func (r *PaymentGateConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this PaymentGateConfig to a PaymentGateConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// PaymentGateConfigParam.Overrides()
func (r PaymentGateConfig) ToParam() PaymentGateConfigParam {
	return param.Override[PaymentGateConfigParam](json.RawMessage(r.RawJSON()))
}

// Gate access to the commit balance based on successful collection of payment.
// Select STRIPE for Metronome to facilitate payment via Stripe. Select EXTERNAL to
// facilitate payment using your own payment integration. Select NONE if you do not
// wish to payment gate the commit balance. With NONE, Metronome still finalizes
// the commit's invoice and sends it to the contract's billing provider.
type PaymentGateConfigPaymentGateType string

const (
	PaymentGateConfigPaymentGateTypeNone     PaymentGateConfigPaymentGateType = "NONE"
	PaymentGateConfigPaymentGateTypeStripe   PaymentGateConfigPaymentGateType = "STRIPE"
	PaymentGateConfigPaymentGateTypeExternal PaymentGateConfigPaymentGateType = "EXTERNAL"
)

// Only applicable if using PRECALCULATED as your tax type.
type PaymentGateConfigPrecalculatedTaxConfig struct {
	// Amount of tax to be applied. This should be in the same currency and
	// denomination as the commit's invoice schedule
	TaxAmount float64 `json:"tax_amount" api:"required"`
	// Name of the tax to be applied. This may be used in an invoice line item
	// description.
	TaxName string `json:"tax_name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TaxAmount   respjson.Field
		TaxName     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentGateConfigPrecalculatedTaxConfig) RawJSON() string { return r.JSON.raw }
func (r *PaymentGateConfigPrecalculatedTaxConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only applicable if using STRIPE as your payment gate type.
type PaymentGateConfigStripeConfig struct {
	// If left blank, will default to INVOICE
	//
	// Any of "INVOICE", "PAYMENT_INTENT".
	PaymentType string `json:"payment_type" api:"required"`
	// Metadata to be added to the Stripe invoice. Only applicable if using INVOICE as
	// your payment type.
	InvoiceMetadata map[string]string `json:"invoice_metadata"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PaymentType     respjson.Field
		InvoiceMetadata respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentGateConfigStripeConfig) RawJSON() string { return r.JSON.raw }
func (r *PaymentGateConfigStripeConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Stripe tax is only supported for Stripe payment gateway. Select NONE if you do
// not wish Metronome to calculate tax on your behalf. Leaving this field blank
// will default to NONE.
type PaymentGateConfigTaxType string

const (
	PaymentGateConfigTaxTypeNone          PaymentGateConfigTaxType = "NONE"
	PaymentGateConfigTaxTypeStripe        PaymentGateConfigTaxType = "STRIPE"
	PaymentGateConfigTaxTypeAnrok         PaymentGateConfigTaxType = "ANROK"
	PaymentGateConfigTaxTypePrecalculated PaymentGateConfigTaxType = "PRECALCULATED"
)

// The property PaymentGateType is required.
type PaymentGateConfigParam struct {
	// Gate access to the commit balance based on successful collection of payment.
	// Select STRIPE for Metronome to facilitate payment via Stripe. Select EXTERNAL to
	// facilitate payment using your own payment integration. Select NONE if you do not
	// wish to payment gate the commit balance. With NONE, Metronome still finalizes
	// the commit's invoice and sends it to the contract's billing provider.
	//
	// Any of "NONE", "STRIPE", "EXTERNAL".
	PaymentGateType PaymentGateConfigPaymentGateType `json:"payment_gate_type,omitzero" api:"required"`
	// Only applicable if using PRECALCULATED as your tax type.
	PrecalculatedTaxConfig PaymentGateConfigPrecalculatedTaxConfigParam `json:"precalculated_tax_config,omitzero"`
	// Only applicable if using STRIPE as your payment gate type.
	StripeConfig PaymentGateConfigStripeConfigParam `json:"stripe_config,omitzero"`
	// Stripe tax is only supported for Stripe payment gateway. Select NONE if you do
	// not wish Metronome to calculate tax on your behalf. Leaving this field blank
	// will default to NONE.
	//
	// Any of "NONE", "STRIPE", "ANROK", "PRECALCULATED".
	TaxType PaymentGateConfigTaxType `json:"tax_type,omitzero"`
	paramObj
}

func (r PaymentGateConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow PaymentGateConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PaymentGateConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only applicable if using PRECALCULATED as your tax type.
//
// The property TaxAmount is required.
type PaymentGateConfigPrecalculatedTaxConfigParam struct {
	// Amount of tax to be applied. This should be in the same currency and
	// denomination as the commit's invoice schedule
	TaxAmount float64 `json:"tax_amount" api:"required"`
	// Name of the tax to be applied. This may be used in an invoice line item
	// description.
	TaxName param.Opt[string] `json:"tax_name,omitzero"`
	paramObj
}

func (r PaymentGateConfigPrecalculatedTaxConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow PaymentGateConfigPrecalculatedTaxConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PaymentGateConfigPrecalculatedTaxConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only applicable if using STRIPE as your payment gate type.
//
// The property PaymentType is required.
type PaymentGateConfigStripeConfigParam struct {
	// If left blank, will default to INVOICE
	//
	// Any of "INVOICE", "PAYMENT_INTENT".
	PaymentType string `json:"payment_type,omitzero" api:"required"`
	// Metadata to be added to the Stripe invoice. Only applicable if using INVOICE as
	// your payment type.
	InvoiceMetadata map[string]string `json:"invoice_metadata,omitzero"`
	paramObj
}

func (r PaymentGateConfigStripeConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow PaymentGateConfigStripeConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PaymentGateConfigStripeConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[PaymentGateConfigStripeConfigParam](
		"payment_type", "INVOICE", "PAYMENT_INTENT",
	)
}

type PaymentGateConfigV2 struct {
	// Gate access to the commit balance based on successful collection of payment.
	// Select STRIPE for Metronome to facilitate payment via Stripe. Select EXTERNAL to
	// facilitate payment using your own payment integration. Select NONE if you do not
	// wish to payment gate the commit balance. With NONE, Metronome still finalizes
	// the commit's invoice and sends it to the contract's billing provider.
	//
	// Any of "NONE", "STRIPE", "EXTERNAL".
	PaymentGateType PaymentGateConfigV2PaymentGateType `json:"payment_gate_type" api:"required"`
	// Only applicable if using PRECALCULATED as your tax type.
	PrecalculatedTaxConfig PaymentGateConfigV2PrecalculatedTaxConfig `json:"precalculated_tax_config"`
	// Only applicable if using STRIPE as your payment gateway type.
	StripeConfig PaymentGateConfigV2StripeConfig `json:"stripe_config"`
	// Stripe tax is only supported for Stripe payment gateway. Select NONE if you do
	// not wish Metronome to calculate tax on your behalf. Leaving this field blank
	// will default to NONE.
	//
	// Any of "NONE", "STRIPE", "ANROK", "PRECALCULATED".
	TaxType PaymentGateConfigV2TaxType `json:"tax_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PaymentGateType        respjson.Field
		PrecalculatedTaxConfig respjson.Field
		StripeConfig           respjson.Field
		TaxType                respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentGateConfigV2) RawJSON() string { return r.JSON.raw }
func (r *PaymentGateConfigV2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this PaymentGateConfigV2 to a PaymentGateConfigV2Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// PaymentGateConfigV2Param.Overrides()
func (r PaymentGateConfigV2) ToParam() PaymentGateConfigV2Param {
	return param.Override[PaymentGateConfigV2Param](json.RawMessage(r.RawJSON()))
}

// Gate access to the commit balance based on successful collection of payment.
// Select STRIPE for Metronome to facilitate payment via Stripe. Select EXTERNAL to
// facilitate payment using your own payment integration. Select NONE if you do not
// wish to payment gate the commit balance. With NONE, Metronome still finalizes
// the commit's invoice and sends it to the contract's billing provider.
type PaymentGateConfigV2PaymentGateType string

const (
	PaymentGateConfigV2PaymentGateTypeNone     PaymentGateConfigV2PaymentGateType = "NONE"
	PaymentGateConfigV2PaymentGateTypeStripe   PaymentGateConfigV2PaymentGateType = "STRIPE"
	PaymentGateConfigV2PaymentGateTypeExternal PaymentGateConfigV2PaymentGateType = "EXTERNAL"
)

// Only applicable if using PRECALCULATED as your tax type.
type PaymentGateConfigV2PrecalculatedTaxConfig struct {
	// Amount of tax to be applied. This should be in the same currency and
	// denomination as the commit's invoice schedule
	TaxAmount float64 `json:"tax_amount" api:"required"`
	// Name of the tax to be applied. This may be used in an invoice line item
	// description.
	TaxName string `json:"tax_name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TaxAmount   respjson.Field
		TaxName     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentGateConfigV2PrecalculatedTaxConfig) RawJSON() string { return r.JSON.raw }
func (r *PaymentGateConfigV2PrecalculatedTaxConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only applicable if using STRIPE as your payment gateway type.
type PaymentGateConfigV2StripeConfig struct {
	// If left blank, will default to INVOICE
	//
	// Any of "INVOICE", "PAYMENT_INTENT".
	PaymentType string `json:"payment_type" api:"required"`
	// Metadata to be added to the Stripe invoice. Only applicable if using INVOICE as
	// your payment type.
	InvoiceMetadata map[string]string `json:"invoice_metadata"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PaymentType     respjson.Field
		InvoiceMetadata respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PaymentGateConfigV2StripeConfig) RawJSON() string { return r.JSON.raw }
func (r *PaymentGateConfigV2StripeConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Stripe tax is only supported for Stripe payment gateway. Select NONE if you do
// not wish Metronome to calculate tax on your behalf. Leaving this field blank
// will default to NONE.
type PaymentGateConfigV2TaxType string

const (
	PaymentGateConfigV2TaxTypeNone          PaymentGateConfigV2TaxType = "NONE"
	PaymentGateConfigV2TaxTypeStripe        PaymentGateConfigV2TaxType = "STRIPE"
	PaymentGateConfigV2TaxTypeAnrok         PaymentGateConfigV2TaxType = "ANROK"
	PaymentGateConfigV2TaxTypePrecalculated PaymentGateConfigV2TaxType = "PRECALCULATED"
)

// The property PaymentGateType is required.
type PaymentGateConfigV2Param struct {
	// Gate access to the commit balance based on successful collection of payment.
	// Select STRIPE for Metronome to facilitate payment via Stripe. Select EXTERNAL to
	// facilitate payment using your own payment integration. Select NONE if you do not
	// wish to payment gate the commit balance. With NONE, Metronome still finalizes
	// the commit's invoice and sends it to the contract's billing provider.
	//
	// Any of "NONE", "STRIPE", "EXTERNAL".
	PaymentGateType PaymentGateConfigV2PaymentGateType `json:"payment_gate_type,omitzero" api:"required"`
	// Only applicable if using PRECALCULATED as your tax type.
	PrecalculatedTaxConfig PaymentGateConfigV2PrecalculatedTaxConfigParam `json:"precalculated_tax_config,omitzero"`
	// Only applicable if using STRIPE as your payment gateway type.
	StripeConfig PaymentGateConfigV2StripeConfigParam `json:"stripe_config,omitzero"`
	// Stripe tax is only supported for Stripe payment gateway. Select NONE if you do
	// not wish Metronome to calculate tax on your behalf. Leaving this field blank
	// will default to NONE.
	//
	// Any of "NONE", "STRIPE", "ANROK", "PRECALCULATED".
	TaxType PaymentGateConfigV2TaxType `json:"tax_type,omitzero"`
	paramObj
}

func (r PaymentGateConfigV2Param) MarshalJSON() (data []byte, err error) {
	type shadow PaymentGateConfigV2Param
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PaymentGateConfigV2Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only applicable if using PRECALCULATED as your tax type.
//
// The property TaxAmount is required.
type PaymentGateConfigV2PrecalculatedTaxConfigParam struct {
	// Amount of tax to be applied. This should be in the same currency and
	// denomination as the commit's invoice schedule
	TaxAmount float64 `json:"tax_amount" api:"required"`
	// Name of the tax to be applied. This may be used in an invoice line item
	// description.
	TaxName param.Opt[string] `json:"tax_name,omitzero"`
	paramObj
}

func (r PaymentGateConfigV2PrecalculatedTaxConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow PaymentGateConfigV2PrecalculatedTaxConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PaymentGateConfigV2PrecalculatedTaxConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only applicable if using STRIPE as your payment gateway type.
//
// The property PaymentType is required.
type PaymentGateConfigV2StripeConfigParam struct {
	// If left blank, will default to INVOICE
	//
	// Any of "INVOICE", "PAYMENT_INTENT".
	PaymentType string `json:"payment_type,omitzero" api:"required"`
	// Metadata to be added to the Stripe invoice. Only applicable if using INVOICE as
	// your payment type.
	InvoiceMetadata map[string]string `json:"invoice_metadata,omitzero"`
	paramObj
}

func (r PaymentGateConfigV2StripeConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow PaymentGateConfigV2StripeConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PaymentGateConfigV2StripeConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[PaymentGateConfigV2StripeConfigParam](
		"payment_type", "INVOICE", "PAYMENT_INTENT",
	)
}

type PrepaidBalanceThresholdConfiguration struct {
	Commit PrepaidBalanceThresholdConfigurationCommit `json:"commit" api:"required"`
	// When set to false, the contract will not be evaluated against the
	// threshold_amount. Toggling to true will result an immediate evaluation,
	// regardless of prior state.
	IsEnabled         bool              `json:"is_enabled" api:"required"`
	PaymentGateConfig PaymentGateConfig `json:"payment_gate_config" api:"required"`
	// Specify the amount the balance should be recharged to.
	RechargeToAmount float64 `json:"recharge_to_amount" api:"required"`
	// Specify the threshold amount for the contract. Each time the contract's prepaid
	// balance lowers to this amount, a threshold charge will be initiated.
	ThresholdAmount float64 `json:"threshold_amount" api:"required"`
	// If provided, the threshold, recharge-to amount, and the resulting threshold
	// commit amount will be in terms of this credit type instead of the fiat currency.
	CustomCreditTypeID    string                                                    `json:"custom_credit_type_id" format:"uuid"`
	DiscountConfiguration PrepaidBalanceThresholdConfigurationDiscountConfiguration `json:"discount_configuration"`
	// Determines which balances are excluded from remaining balance calculation for
	// threshold billing.
	ThresholdBalanceSpecifiers []PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifier `json:"threshold_balance_specifiers"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Commit                     respjson.Field
		IsEnabled                  respjson.Field
		PaymentGateConfig          respjson.Field
		RechargeToAmount           respjson.Field
		ThresholdAmount            respjson.Field
		CustomCreditTypeID         respjson.Field
		DiscountConfiguration      respjson.Field
		ThresholdBalanceSpecifiers respjson.Field
		ExtraFields                map[string]respjson.Field
		raw                        string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfiguration) RawJSON() string { return r.JSON.raw }
func (r *PrepaidBalanceThresholdConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this PrepaidBalanceThresholdConfiguration to a
// PrepaidBalanceThresholdConfigurationParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// PrepaidBalanceThresholdConfigurationParam.Overrides()
func (r PrepaidBalanceThresholdConfiguration) ToParam() PrepaidBalanceThresholdConfigurationParam {
	return param.Override[PrepaidBalanceThresholdConfigurationParam](json.RawMessage(r.RawJSON()))
}

type PrepaidBalanceThresholdConfigurationCommit struct {
	// Which products the threshold commit applies to. If applicable_product_ids,
	// applicable_product_tags or specifiers are not provided, the commit applies to
	// all products.
	ApplicableProductIDs []string `json:"applicable_product_ids" format:"uuid"`
	// Which tags the threshold commit applies to. If applicable_product_ids,
	// applicable_product_tags or specifiers are not provided, the commit applies to
	// all products.
	ApplicableProductTags []string `json:"applicable_product_tags"`
	// The length of time the created commit will be valid, starting from the end of
	// the invoice's service period. If not provided, defaults to one year.
	Duration PrepaidBalanceThresholdConfigurationCommitDuration `json:"duration"`
	// Whether the created commits will be charged at commit rate or list rate.
	//
	// Any of "COMMIT_RATE", "LIST_RATE".
	RateType string `json:"rate_type"`
	// Fraction of the created commit's unused balance that will roll over. Must be
	// between 0 and 1.
	RolloverFraction float64 `json:"rollover_fraction"`
	// List of filters that determine what kind of customer usage draws down a commit
	// or credit. A customer's usage needs to meet the condition of at least one of the
	// specifiers to contribute to a commit's or credit's drawdown. This field cannot
	// be used together with `applicable_product_ids` or `applicable_product_tags`.
	Specifiers []CommitSpecifierInput `json:"specifiers"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ApplicableProductIDs  respjson.Field
		ApplicableProductTags respjson.Field
		Duration              respjson.Field
		RateType              respjson.Field
		RolloverFraction      respjson.Field
		Specifiers            respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
	BaseThresholdCommit
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationCommit) RawJSON() string { return r.JSON.raw }
func (r *PrepaidBalanceThresholdConfigurationCommit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The length of time the created commit will be valid, starting from the end of
// the invoice's service period. If not provided, defaults to one year.
type PrepaidBalanceThresholdConfigurationCommitDuration struct {
	// Any of "DAYS", "WEEKS", "MONTHS", "YEARS".
	Unit  string `json:"unit" api:"required"`
	Value int64  `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Unit        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationCommitDuration) RawJSON() string { return r.JSON.raw }
func (r *PrepaidBalanceThresholdConfigurationCommitDuration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrepaidBalanceThresholdConfigurationDiscountConfiguration struct {
	// The fraction of the original amount that the customer pays after applying the
	// discount. For example, 0.85 means the customer pays 85% of the original amount
	// (a 15% discount).
	PaymentFraction float64 `json:"payment_fraction" api:"required"`
	// If provided, the discount stops applying once the spend tracker has accumulated
	// this much spend in the billing period.
	Cap PrepaidBalanceThresholdConfigurationDiscountConfigurationCap `json:"cap"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PaymentFraction respjson.Field
		Cap             respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationDiscountConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *PrepaidBalanceThresholdConfigurationDiscountConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// If provided, the discount stops applying once the spend tracker has accumulated
// this much spend in the billing period.
type PrepaidBalanceThresholdConfigurationDiscountConfigurationCap struct {
	// Accumulated spend ceiling above which the discount stops applying.
	Amount float64 `json:"amount" api:"required"`
	// Alias of the spend tracker this cap is measured against.
	SpendTrackerAlias string `json:"spend_tracker_alias" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount            respjson.Field
		SpendTrackerAlias respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationDiscountConfigurationCap) RawJSON() string {
	return r.JSON.raw
}
func (r *PrepaidBalanceThresholdConfigurationDiscountConfigurationCap) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifier struct {
	// If any of the exclude specifier is met, the balance is not considered when
	// evaluating threshold billing
	Exclude []PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExclude `json:"exclude" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Exclude     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifier) RawJSON() string {
	return r.JSON.raw
}
func (r *PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifier) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExclude struct {
	// If provided, balances with all the custom fields will not be considered when
	// evaluating threshold billing
	CustomFieldFilters []PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeCustomFieldFilter `json:"custom_field_filters" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CustomFieldFilters respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExclude) RawJSON() string {
	return r.JSON.raw
}
func (r *PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExclude) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeCustomFieldFilter struct {
	// Any of "Commit", "ContractCredit", "ContractCreditOrCommit".
	Entity string `json:"entity" api:"required"`
	Key    string `json:"key" api:"required"`
	Value  string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entity      respjson.Field
		Key         respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeCustomFieldFilter) RawJSON() string {
	return r.JSON.raw
}
func (r *PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeCustomFieldFilter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Commit, IsEnabled, PaymentGateConfig, RechargeToAmount,
// ThresholdAmount are required.
type PrepaidBalanceThresholdConfigurationParam struct {
	Commit PrepaidBalanceThresholdConfigurationCommitParam `json:"commit,omitzero" api:"required"`
	// When set to false, the contract will not be evaluated against the
	// threshold_amount. Toggling to true will result an immediate evaluation,
	// regardless of prior state.
	IsEnabled         bool                   `json:"is_enabled" api:"required"`
	PaymentGateConfig PaymentGateConfigParam `json:"payment_gate_config,omitzero" api:"required"`
	// Specify the amount the balance should be recharged to.
	RechargeToAmount float64 `json:"recharge_to_amount" api:"required"`
	// Specify the threshold amount for the contract. Each time the contract's prepaid
	// balance lowers to this amount, a threshold charge will be initiated.
	ThresholdAmount float64 `json:"threshold_amount" api:"required"`
	// If provided, the threshold, recharge-to amount, and the resulting threshold
	// commit amount will be in terms of this credit type instead of the fiat currency.
	CustomCreditTypeID    param.Opt[string]                                              `json:"custom_credit_type_id,omitzero" format:"uuid"`
	DiscountConfiguration PrepaidBalanceThresholdConfigurationDiscountConfigurationParam `json:"discount_configuration,omitzero"`
	// Determines which balances are excluded from remaining balance calculation for
	// threshold billing.
	ThresholdBalanceSpecifiers []PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierParam `json:"threshold_balance_specifiers,omitzero"`
	paramObj
}

func (r PrepaidBalanceThresholdConfigurationParam) MarshalJSON() (data []byte, err error) {
	type shadow PrepaidBalanceThresholdConfigurationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepaidBalanceThresholdConfigurationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrepaidBalanceThresholdConfigurationCommitParam struct {
	// Which products the threshold commit applies to. If applicable_product_ids,
	// applicable_product_tags or specifiers are not provided, the commit applies to
	// all products.
	ApplicableProductIDs []string `json:"applicable_product_ids,omitzero" format:"uuid"`
	// Which tags the threshold commit applies to. If applicable_product_ids,
	// applicable_product_tags or specifiers are not provided, the commit applies to
	// all products.
	ApplicableProductTags []string `json:"applicable_product_tags,omitzero"`
	// The length of time the created commit will be valid, starting from the end of
	// the invoice's service period. If not provided, defaults to one year.
	Duration PrepaidBalanceThresholdConfigurationCommitDurationParam `json:"duration,omitzero"`
	// Whether the created commits will be charged at commit rate or list rate.
	RateType string `json:"rate_type,omitzero"`
	// Fraction of the created commit's unused balance that will roll over. Must be
	// between 0 and 1.
	RolloverFraction param.Opt[float64] `json:"rollover_fraction,omitzero"`
	// List of filters that determine what kind of customer usage draws down a commit
	// or credit. A customer's usage needs to meet the condition of at least one of the
	// specifiers to contribute to a commit's or credit's drawdown. This field cannot
	// be used together with `applicable_product_ids` or `applicable_product_tags`.
	Specifiers []CommitSpecifierInputParam `json:"specifiers,omitzero"`
	BaseThresholdCommitParam
}

func (r PrepaidBalanceThresholdConfigurationCommitParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*PrepaidBalanceThresholdConfigurationCommitParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

// The length of time the created commit will be valid, starting from the end of
// the invoice's service period. If not provided, defaults to one year.
//
// The properties Unit, Value are required.
type PrepaidBalanceThresholdConfigurationCommitDurationParam struct {
	// Any of "DAYS", "WEEKS", "MONTHS", "YEARS".
	Unit  string `json:"unit,omitzero" api:"required"`
	Value int64  `json:"value" api:"required"`
	paramObj
}

func (r PrepaidBalanceThresholdConfigurationCommitDurationParam) MarshalJSON() (data []byte, err error) {
	type shadow PrepaidBalanceThresholdConfigurationCommitDurationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepaidBalanceThresholdConfigurationCommitDurationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[PrepaidBalanceThresholdConfigurationCommitDurationParam](
		"unit", "DAYS", "WEEKS", "MONTHS", "YEARS",
	)
}

// The property PaymentFraction is required.
type PrepaidBalanceThresholdConfigurationDiscountConfigurationParam struct {
	// The fraction of the original amount that the customer pays after applying the
	// discount. For example, 0.85 means the customer pays 85% of the original amount
	// (a 15% discount).
	PaymentFraction float64 `json:"payment_fraction" api:"required"`
	// If provided, the discount stops applying once the spend tracker has accumulated
	// this much spend in the billing period.
	Cap PrepaidBalanceThresholdConfigurationDiscountConfigurationCapParam `json:"cap,omitzero"`
	paramObj
}

func (r PrepaidBalanceThresholdConfigurationDiscountConfigurationParam) MarshalJSON() (data []byte, err error) {
	type shadow PrepaidBalanceThresholdConfigurationDiscountConfigurationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepaidBalanceThresholdConfigurationDiscountConfigurationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// If provided, the discount stops applying once the spend tracker has accumulated
// this much spend in the billing period.
//
// The properties Amount, SpendTrackerAlias are required.
type PrepaidBalanceThresholdConfigurationDiscountConfigurationCapParam struct {
	// Accumulated spend ceiling above which the discount stops applying.
	Amount float64 `json:"amount" api:"required"`
	// Alias of the spend tracker this cap is measured against.
	SpendTrackerAlias string `json:"spend_tracker_alias" api:"required"`
	paramObj
}

func (r PrepaidBalanceThresholdConfigurationDiscountConfigurationCapParam) MarshalJSON() (data []byte, err error) {
	type shadow PrepaidBalanceThresholdConfigurationDiscountConfigurationCapParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepaidBalanceThresholdConfigurationDiscountConfigurationCapParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Exclude is required.
type PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierParam struct {
	// If any of the exclude specifier is met, the balance is not considered when
	// evaluating threshold billing
	Exclude []PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeParam `json:"exclude,omitzero" api:"required"`
	paramObj
}

func (r PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierParam) MarshalJSON() (data []byte, err error) {
	type shadow PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property CustomFieldFilters is required.
type PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeParam struct {
	// If provided, balances with all the custom fields will not be considered when
	// evaluating threshold billing
	CustomFieldFilters []PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeCustomFieldFilterParam `json:"custom_field_filters,omitzero" api:"required"`
	paramObj
}

func (r PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeParam) MarshalJSON() (data []byte, err error) {
	type shadow PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Entity, Key, Value are required.
type PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeCustomFieldFilterParam struct {
	// Any of "Commit", "ContractCredit", "ContractCreditOrCommit".
	Entity string `json:"entity,omitzero" api:"required"`
	Key    string `json:"key" api:"required"`
	Value  string `json:"value" api:"required"`
	paramObj
}

func (r PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeCustomFieldFilterParam) MarshalJSON() (data []byte, err error) {
	type shadow PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeCustomFieldFilterParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeCustomFieldFilterParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeCustomFieldFilterParam](
		"entity", "Commit", "ContractCredit", "ContractCreditOrCommit",
	)
}

type PrepaidBalanceThresholdConfigurationV2 struct {
	Commit PrepaidBalanceThresholdConfigurationV2Commit `json:"commit" api:"required"`
	// When set to false, the contract will not be evaluated against the
	// threshold_amount. Toggling to true will result an immediate evaluation,
	// regardless of prior state.
	IsEnabled         bool                `json:"is_enabled" api:"required"`
	PaymentGateConfig PaymentGateConfigV2 `json:"payment_gate_config" api:"required"`
	// Specify the amount the balance should be recharged to.
	RechargeToAmount float64 `json:"recharge_to_amount" api:"required"`
	// Specify the threshold amount for the contract. Each time the contract's balance
	// lowers to this amount, a threshold charge will be initiated.
	ThresholdAmount float64 `json:"threshold_amount" api:"required"`
	// If provided, the threshold, recharge-to amount, and the resulting threshold
	// commit amount will be in terms of this credit type instead of the fiat currency.
	CustomCreditTypeID    string                                                      `json:"custom_credit_type_id" format:"uuid"`
	DiscountConfiguration PrepaidBalanceThresholdConfigurationV2DiscountConfiguration `json:"discount_configuration"`
	// Determines which balances are excluded from remaining balance calculation for
	// threshold billing.
	ThresholdBalanceSpecifiers []PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifier `json:"threshold_balance_specifiers"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Commit                     respjson.Field
		IsEnabled                  respjson.Field
		PaymentGateConfig          respjson.Field
		RechargeToAmount           respjson.Field
		ThresholdAmount            respjson.Field
		CustomCreditTypeID         respjson.Field
		DiscountConfiguration      respjson.Field
		ThresholdBalanceSpecifiers respjson.Field
		ExtraFields                map[string]respjson.Field
		raw                        string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationV2) RawJSON() string { return r.JSON.raw }
func (r *PrepaidBalanceThresholdConfigurationV2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this PrepaidBalanceThresholdConfigurationV2 to a
// PrepaidBalanceThresholdConfigurationV2Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// PrepaidBalanceThresholdConfigurationV2Param.Overrides()
func (r PrepaidBalanceThresholdConfigurationV2) ToParam() PrepaidBalanceThresholdConfigurationV2Param {
	return param.Override[PrepaidBalanceThresholdConfigurationV2Param](json.RawMessage(r.RawJSON()))
}

type PrepaidBalanceThresholdConfigurationV2Commit struct {
	// Which products the threshold commit applies to. If applicable_product_ids,
	// applicable_product_tags or specifiers are not provided, the commit applies to
	// all products.
	ApplicableProductIDs []string `json:"applicable_product_ids" format:"uuid"`
	// Which tags the threshold commit applies to. If applicable_product_ids,
	// applicable_product_tags or specifiers are not provided, the commit applies to
	// all products.
	ApplicableProductTags []string `json:"applicable_product_tags"`
	// The length of time the created commit will be valid, starting from the end of
	// the invoice's service period. If not provided, defaults to one year.
	Duration PrepaidBalanceThresholdConfigurationV2CommitDuration `json:"duration"`
	// Whether the created commits will be charged at commit rate or list rate.
	//
	// Any of "COMMIT_RATE", "LIST_RATE".
	RateType string `json:"rate_type"`
	// Fraction of the created commit's unused balance that will roll over. Must be
	// between 0 and 1.
	RolloverFraction float64 `json:"rollover_fraction"`
	// List of filters that determine what kind of customer usage draws down a commit
	// or credit. A customer's usage needs to meet the condition of at least one of the
	// specifiers to contribute to a commit's or credit's drawdown. This field cannot
	// be used together with `applicable_product_ids` or `applicable_product_tags`.
	// Instead, to target usage by product or product tag, pass those values in the
	// body of `specifiers`.
	Specifiers []CommitSpecifierInput `json:"specifiers"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ApplicableProductIDs  respjson.Field
		ApplicableProductTags respjson.Field
		Duration              respjson.Field
		RateType              respjson.Field
		RolloverFraction      respjson.Field
		Specifiers            respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
	BaseThresholdCommit
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationV2Commit) RawJSON() string { return r.JSON.raw }
func (r *PrepaidBalanceThresholdConfigurationV2Commit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The length of time the created commit will be valid, starting from the end of
// the invoice's service period. If not provided, defaults to one year.
type PrepaidBalanceThresholdConfigurationV2CommitDuration struct {
	// Any of "DAYS", "WEEKS", "MONTHS", "YEARS".
	Unit  string `json:"unit" api:"required"`
	Value int64  `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Unit        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationV2CommitDuration) RawJSON() string { return r.JSON.raw }
func (r *PrepaidBalanceThresholdConfigurationV2CommitDuration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrepaidBalanceThresholdConfigurationV2DiscountConfiguration struct {
	// The fraction of the original amount that the customer pays after applying the
	// discount. For example, 0.85 means the customer pays 85% of the original amount
	// (a 15% discount).
	PaymentFraction float64 `json:"payment_fraction" api:"required"`
	// If provided, the discount stops applying once the spend tracker has accumulated
	// this much spend in the billing period.
	Cap PrepaidBalanceThresholdConfigurationV2DiscountConfigurationCap `json:"cap"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PaymentFraction respjson.Field
		Cap             respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationV2DiscountConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *PrepaidBalanceThresholdConfigurationV2DiscountConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// If provided, the discount stops applying once the spend tracker has accumulated
// this much spend in the billing period.
type PrepaidBalanceThresholdConfigurationV2DiscountConfigurationCap struct {
	// Accumulated spend ceiling above which the discount stops applying.
	Amount float64 `json:"amount" api:"required"`
	// Alias of the spend tracker this cap is measured against.
	SpendTrackerAlias string `json:"spend_tracker_alias" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount            respjson.Field
		SpendTrackerAlias respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationV2DiscountConfigurationCap) RawJSON() string {
	return r.JSON.raw
}
func (r *PrepaidBalanceThresholdConfigurationV2DiscountConfigurationCap) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifier struct {
	Exclude []PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExclude `json:"exclude" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Exclude     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifier) RawJSON() string {
	return r.JSON.raw
}
func (r *PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifier) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExclude struct {
	CustomFieldFilters []PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeCustomFieldFilter `json:"custom_field_filters" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CustomFieldFilters respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExclude) RawJSON() string {
	return r.JSON.raw
}
func (r *PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExclude) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeCustomFieldFilter struct {
	// Any of "Commit", "ContractCredit", "ContractCreditOrCommit".
	Entity string `json:"entity" api:"required"`
	Key    string `json:"key" api:"required"`
	Value  string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entity      respjson.Field
		Key         respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeCustomFieldFilter) RawJSON() string {
	return r.JSON.raw
}
func (r *PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeCustomFieldFilter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Commit, IsEnabled, PaymentGateConfig, RechargeToAmount,
// ThresholdAmount are required.
type PrepaidBalanceThresholdConfigurationV2Param struct {
	Commit PrepaidBalanceThresholdConfigurationV2CommitParam `json:"commit,omitzero" api:"required"`
	// When set to false, the contract will not be evaluated against the
	// threshold_amount. Toggling to true will result an immediate evaluation,
	// regardless of prior state.
	IsEnabled         bool                     `json:"is_enabled" api:"required"`
	PaymentGateConfig PaymentGateConfigV2Param `json:"payment_gate_config,omitzero" api:"required"`
	// Specify the amount the balance should be recharged to.
	RechargeToAmount float64 `json:"recharge_to_amount" api:"required"`
	// Specify the threshold amount for the contract. Each time the contract's balance
	// lowers to this amount, a threshold charge will be initiated.
	ThresholdAmount float64 `json:"threshold_amount" api:"required"`
	// If provided, the threshold, recharge-to amount, and the resulting threshold
	// commit amount will be in terms of this credit type instead of the fiat currency.
	CustomCreditTypeID    param.Opt[string]                                                `json:"custom_credit_type_id,omitzero" format:"uuid"`
	DiscountConfiguration PrepaidBalanceThresholdConfigurationV2DiscountConfigurationParam `json:"discount_configuration,omitzero"`
	// Determines which balances are excluded from remaining balance calculation for
	// threshold billing.
	ThresholdBalanceSpecifiers []PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierParam `json:"threshold_balance_specifiers,omitzero"`
	paramObj
}

func (r PrepaidBalanceThresholdConfigurationV2Param) MarshalJSON() (data []byte, err error) {
	type shadow PrepaidBalanceThresholdConfigurationV2Param
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepaidBalanceThresholdConfigurationV2Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrepaidBalanceThresholdConfigurationV2CommitParam struct {
	// Which products the threshold commit applies to. If applicable_product_ids,
	// applicable_product_tags or specifiers are not provided, the commit applies to
	// all products.
	ApplicableProductIDs []string `json:"applicable_product_ids,omitzero" format:"uuid"`
	// Which tags the threshold commit applies to. If applicable_product_ids,
	// applicable_product_tags or specifiers are not provided, the commit applies to
	// all products.
	ApplicableProductTags []string `json:"applicable_product_tags,omitzero"`
	// The length of time the created commit will be valid, starting from the end of
	// the invoice's service period. If not provided, defaults to one year.
	Duration PrepaidBalanceThresholdConfigurationV2CommitDurationParam `json:"duration,omitzero"`
	// Whether the created commits will be charged at commit rate or list rate.
	RateType string `json:"rate_type,omitzero"`
	// Fraction of the created commit's unused balance that will roll over. Must be
	// between 0 and 1.
	RolloverFraction param.Opt[float64] `json:"rollover_fraction,omitzero"`
	// List of filters that determine what kind of customer usage draws down a commit
	// or credit. A customer's usage needs to meet the condition of at least one of the
	// specifiers to contribute to a commit's or credit's drawdown. This field cannot
	// be used together with `applicable_product_ids` or `applicable_product_tags`.
	// Instead, to target usage by product or product tag, pass those values in the
	// body of `specifiers`.
	Specifiers []CommitSpecifierInputParam `json:"specifiers,omitzero"`
	BaseThresholdCommitParam
}

func (r PrepaidBalanceThresholdConfigurationV2CommitParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*PrepaidBalanceThresholdConfigurationV2CommitParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

// The length of time the created commit will be valid, starting from the end of
// the invoice's service period. If not provided, defaults to one year.
//
// The properties Unit, Value are required.
type PrepaidBalanceThresholdConfigurationV2CommitDurationParam struct {
	// Any of "DAYS", "WEEKS", "MONTHS", "YEARS".
	Unit  string `json:"unit,omitzero" api:"required"`
	Value int64  `json:"value" api:"required"`
	paramObj
}

func (r PrepaidBalanceThresholdConfigurationV2CommitDurationParam) MarshalJSON() (data []byte, err error) {
	type shadow PrepaidBalanceThresholdConfigurationV2CommitDurationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepaidBalanceThresholdConfigurationV2CommitDurationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[PrepaidBalanceThresholdConfigurationV2CommitDurationParam](
		"unit", "DAYS", "WEEKS", "MONTHS", "YEARS",
	)
}

// The property PaymentFraction is required.
type PrepaidBalanceThresholdConfigurationV2DiscountConfigurationParam struct {
	// The fraction of the original amount that the customer pays after applying the
	// discount. For example, 0.85 means the customer pays 85% of the original amount
	// (a 15% discount).
	PaymentFraction float64 `json:"payment_fraction" api:"required"`
	// If provided, the discount stops applying once the spend tracker has accumulated
	// this much spend in the billing period.
	Cap PrepaidBalanceThresholdConfigurationV2DiscountConfigurationCapParam `json:"cap,omitzero"`
	paramObj
}

func (r PrepaidBalanceThresholdConfigurationV2DiscountConfigurationParam) MarshalJSON() (data []byte, err error) {
	type shadow PrepaidBalanceThresholdConfigurationV2DiscountConfigurationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepaidBalanceThresholdConfigurationV2DiscountConfigurationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// If provided, the discount stops applying once the spend tracker has accumulated
// this much spend in the billing period.
//
// The properties Amount, SpendTrackerAlias are required.
type PrepaidBalanceThresholdConfigurationV2DiscountConfigurationCapParam struct {
	// Accumulated spend ceiling above which the discount stops applying.
	Amount float64 `json:"amount" api:"required"`
	// Alias of the spend tracker this cap is measured against.
	SpendTrackerAlias string `json:"spend_tracker_alias" api:"required"`
	paramObj
}

func (r PrepaidBalanceThresholdConfigurationV2DiscountConfigurationCapParam) MarshalJSON() (data []byte, err error) {
	type shadow PrepaidBalanceThresholdConfigurationV2DiscountConfigurationCapParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepaidBalanceThresholdConfigurationV2DiscountConfigurationCapParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Exclude is required.
type PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierParam struct {
	Exclude []PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeParam `json:"exclude,omitzero" api:"required"`
	paramObj
}

func (r PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierParam) MarshalJSON() (data []byte, err error) {
	type shadow PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property CustomFieldFilters is required.
type PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeParam struct {
	CustomFieldFilters []PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeCustomFieldFilterParam `json:"custom_field_filters,omitzero" api:"required"`
	paramObj
}

func (r PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeParam) MarshalJSON() (data []byte, err error) {
	type shadow PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Entity, Key, Value are required.
type PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeCustomFieldFilterParam struct {
	// Any of "Commit", "ContractCredit", "ContractCreditOrCommit".
	Entity string `json:"entity,omitzero" api:"required"`
	Key    string `json:"key" api:"required"`
	Value  string `json:"value" api:"required"`
	paramObj
}

func (r PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeCustomFieldFilterParam) MarshalJSON() (data []byte, err error) {
	type shadow PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeCustomFieldFilterParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeCustomFieldFilterParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[PrepaidBalanceThresholdConfigurationV2ThresholdBalanceSpecifierExcludeCustomFieldFilterParam](
		"entity", "Commit", "ContractCredit", "ContractCreditOrCommit",
	)
}

type PropertyFilter struct {
	// The name of the event property.
	Name string `json:"name" api:"required"`
	// Determines whether the property must exist in the event. If true, only events
	// with this property will pass the filter. If false, only events without this
	// property will pass the filter. If null or omitted, the existence of the property
	// is optional.
	Exists bool `json:"exists"`
	// Specifies the allowed values for the property to match an event. An event will
	// pass the filter only if its property value is included in this list. If
	// undefined, all property values will pass the filter. Must be non-empty if
	// present.
	InValues []string `json:"in_values"`
	// Specifies the values that prevent an event from matching the filter. An event
	// will not pass the filter if its property value is included in this list. If null
	// or empty, all property values will pass the filter. Must be non-empty if
	// present.
	NotInValues []string `json:"not_in_values"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Exists      respjson.Field
		InValues    respjson.Field
		NotInValues respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PropertyFilter) RawJSON() string { return r.JSON.raw }
func (r *PropertyFilter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this PropertyFilter to a PropertyFilterParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// PropertyFilterParam.Overrides()
func (r PropertyFilter) ToParam() PropertyFilterParam {
	return param.Override[PropertyFilterParam](json.RawMessage(r.RawJSON()))
}

// The property Name is required.
type PropertyFilterParam struct {
	// The name of the event property.
	Name string `json:"name" api:"required"`
	// Determines whether the property must exist in the event. If true, only events
	// with this property will pass the filter. If false, only events without this
	// property will pass the filter. If null or omitted, the existence of the property
	// is optional.
	Exists param.Opt[bool] `json:"exists,omitzero"`
	// Specifies the allowed values for the property to match an event. An event will
	// pass the filter only if its property value is included in this list. If
	// undefined, all property values will pass the filter. Must be non-empty if
	// present.
	InValues []string `json:"in_values,omitzero"`
	// Specifies the values that prevent an event from matching the filter. An event
	// will not pass the filter if its property value is included in this list. If null
	// or empty, all property values will pass the filter. Must be non-empty if
	// present.
	NotInValues []string `json:"not_in_values,omitzero"`
	paramObj
}

func (r PropertyFilterParam) MarshalJSON() (data []byte, err error) {
	type shadow PropertyFilterParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PropertyFilterParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProService struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// Maximum amount for the term.
	MaxAmount float64 `json:"max_amount" api:"required"`
	ProductID string  `json:"product_id" api:"required" format:"uuid"`
	// Quantity for the charge. Will be multiplied by unit_price to determine the
	// amount.
	Quantity float64 `json:"quantity" api:"required"`
	// Unit price for the charge. Will be multiplied by quantity to determine the
	// amount and must be specified.
	UnitPrice float64 `json:"unit_price" api:"required"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields map[string]string `json:"custom_fields"`
	Description  string            `json:"description"`
	// This field's availability is dependent on your client's configuration.
	NetsuiteSalesOrderID string `json:"netsuite_sales_order_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		MaxAmount            respjson.Field
		ProductID            respjson.Field
		Quantity             respjson.Field
		UnitPrice            respjson.Field
		CustomFields         respjson.Field
		Description          respjson.Field
		NetsuiteSalesOrderID respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProService) RawJSON() string { return r.JSON.raw }
func (r *ProService) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Rate struct {
	// Any of "FLAT", "PERCENTAGE", "SUBSCRIPTION", "CUSTOM", "TIERED",
	// "TIERED_PERCENTAGE".
	RateType   RateRateType   `json:"rate_type" api:"required"`
	CreditType CreditTypeData `json:"credit_type"`
	// Only set for CUSTOM rate_type. This field is interpreted by custom rate
	// processors.
	CustomRate map[string]any `json:"custom_rate"`
	// Default proration configuration. Only valid for SUBSCRIPTION rate_type. Must be
	// set to true.
	IsProrated bool `json:"is_prorated"`
	// Default price. For FLAT rate_type, this must be >=0. For PERCENTAGE rate_type,
	// this is a decimal fraction, e.g. use 0.1 for 10%; this must be >=0 and <=1.
	Price float64 `json:"price"`
	// if pricing groups are used, this will contain the values used to calculate the
	// price
	PricingGroupValues map[string]string `json:"pricing_group_values"`
	// Default quantity. For SUBSCRIPTION rate_type, this must be >=0.
	Quantity float64 `json:"quantity"`
	// Only set for TIERED rate_type.
	Tiers []Tier `json:"tiers"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RateType           respjson.Field
		CreditType         respjson.Field
		CustomRate         respjson.Field
		IsProrated         respjson.Field
		Price              respjson.Field
		PricingGroupValues respjson.Field
		Quantity           respjson.Field
		Tiers              respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Rate) RawJSON() string { return r.JSON.raw }
func (r *Rate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RateRateType string

const (
	RateRateTypeFlat             RateRateType = "FLAT"
	RateRateTypePercentage       RateRateType = "PERCENTAGE"
	RateRateTypeSubscription     RateRateType = "SUBSCRIPTION"
	RateRateTypeCustom           RateRateType = "CUSTOM"
	RateRateTypeTiered           RateRateType = "TIERED"
	RateRateTypeTieredPercentage RateRateType = "TIERED_PERCENTAGE"
)

type RecurringCommitSubscriptionConfig struct {
	// Any of "INDIVIDUAL", "POOLED".
	Allocation              RecurringCommitSubscriptionConfigAllocation              `json:"allocation" api:"required"`
	ApplySeatIncreaseConfig RecurringCommitSubscriptionConfigApplySeatIncreaseConfig `json:"apply_seat_increase_config" api:"required"`
	SubscriptionID          string                                                   `json:"subscription_id" api:"required" format:"uuid"`
	// Controls when a customer can access recurring commit or credit child balances
	// when the attached subscription is payment-gated. `BILLING_PERIOD_PAID` releases
	// each balance after payment for its billing period.
	// `INITIAL_BILLING_PERIOD_PAID_ONLY` releases all balances after the first
	// payment.
	//
	// Any of "BILLING_PERIOD_PAID", "INITIAL_BILLING_PERIOD_PAID_ONLY".
	AccessPolicy RecurringCommitSubscriptionConfigAccessPolicy `json:"access_policy"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Allocation              respjson.Field
		ApplySeatIncreaseConfig respjson.Field
		SubscriptionID          respjson.Field
		AccessPolicy            respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RecurringCommitSubscriptionConfig) RawJSON() string { return r.JSON.raw }
func (r *RecurringCommitSubscriptionConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RecurringCommitSubscriptionConfigAllocation string

const (
	RecurringCommitSubscriptionConfigAllocationIndividual RecurringCommitSubscriptionConfigAllocation = "INDIVIDUAL"
	RecurringCommitSubscriptionConfigAllocationPooled     RecurringCommitSubscriptionConfigAllocation = "POOLED"
)

type RecurringCommitSubscriptionConfigApplySeatIncreaseConfig struct {
	// Indicates whether a mid-period seat increase should be prorated.
	IsProrated bool `json:"is_prorated" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IsProrated  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RecurringCommitSubscriptionConfigApplySeatIncreaseConfig) RawJSON() string { return r.JSON.raw }
func (r *RecurringCommitSubscriptionConfigApplySeatIncreaseConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Controls when a customer can access recurring commit or credit child balances
// when the attached subscription is payment-gated. `BILLING_PERIOD_PAID` releases
// each balance after payment for its billing period.
// `INITIAL_BILLING_PERIOD_PAID_ONLY` releases all balances after the first
// payment.
type RecurringCommitSubscriptionConfigAccessPolicy string

const (
	RecurringCommitSubscriptionConfigAccessPolicyBillingPeriodPaid            RecurringCommitSubscriptionConfigAccessPolicy = "BILLING_PERIOD_PAID"
	RecurringCommitSubscriptionConfigAccessPolicyInitialBillingPeriodPaidOnly RecurringCommitSubscriptionConfigAccessPolicy = "INITIAL_BILLING_PERIOD_PAID_ONLY"
)

type ScheduledCharge struct {
	ID         string                 `json:"id" api:"required" format:"uuid"`
	Product    ScheduledChargeProduct `json:"product" api:"required"`
	Schedule   SchedulePointInTime    `json:"schedule" api:"required"`
	ArchivedAt time.Time              `json:"archived_at" format:"date-time"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields map[string]string `json:"custom_fields"`
	// displayed on invoices
	Name string `json:"name"`
	// This field's availability is dependent on your client's configuration.
	NetsuiteSalesOrderID string `json:"netsuite_sales_order_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		Product              respjson.Field
		Schedule             respjson.Field
		ArchivedAt           respjson.Field
		CustomFields         respjson.Field
		Name                 respjson.Field
		NetsuiteSalesOrderID respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ScheduledCharge) RawJSON() string { return r.JSON.raw }
func (r *ScheduledCharge) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ScheduledChargeProduct struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ScheduledChargeProduct) RawJSON() string { return r.JSON.raw }
func (r *ScheduledChargeProduct) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ScheduleDuration struct {
	ScheduleItems []ScheduleDurationScheduleItem `json:"schedule_items" api:"required"`
	// Indicates how the balance is drawn down. `SPEND` deducts the dollar cost of
	// usage. `QUANTITY` deducts the number of units used.
	//
	// Any of "SPEND", "QUANTITY".
	AccessType ScheduleDurationAccessType `json:"access_type"`
	CreditType CreditTypeData             `json:"credit_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ScheduleItems respjson.Field
		AccessType    respjson.Field
		CreditType    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ScheduleDuration) RawJSON() string { return r.JSON.raw }
func (r *ScheduleDuration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ScheduleDurationScheduleItem struct {
	ID           string    `json:"id" api:"required" format:"uuid"`
	Amount       float64   `json:"amount" api:"required"`
	EndingBefore time.Time `json:"ending_before" api:"required" format:"date-time"`
	StartingAt   time.Time `json:"starting_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		Amount       respjson.Field
		EndingBefore respjson.Field
		StartingAt   respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ScheduleDurationScheduleItem) RawJSON() string { return r.JSON.raw }
func (r *ScheduleDurationScheduleItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Indicates how the balance is drawn down. `SPEND` deducts the dollar cost of
// usage. `QUANTITY` deducts the number of units used.
type ScheduleDurationAccessType string

const (
	ScheduleDurationAccessTypeSpend    ScheduleDurationAccessType = "SPEND"
	ScheduleDurationAccessTypeQuantity ScheduleDurationAccessType = "QUANTITY"
)

type SchedulePointInTime struct {
	CreditType CreditTypeData `json:"credit_type"`
	// This field is only applicable to commit invoice schedules. If true, this
	// schedule will not generate an invoice.
	DoNotInvoice bool `json:"do_not_invoice"`
	// Conversion rate from unused quantity units to the invoice currency for a
	// quantity-based postpaid commit.
	QuantityToFiatConversionRate float64                           `json:"quantity_to_fiat_conversion_rate"`
	ScheduleItems                []SchedulePointInTimeScheduleItem `json:"schedule_items"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditType                   respjson.Field
		DoNotInvoice                 respjson.Field
		QuantityToFiatConversionRate respjson.Field
		ScheduleItems                respjson.Field
		ExtraFields                  map[string]respjson.Field
		raw                          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SchedulePointInTime) RawJSON() string { return r.JSON.raw }
func (r *SchedulePointInTime) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SchedulePointInTimeScheduleItem struct {
	ID        string    `json:"id" api:"required" format:"uuid"`
	Amount    float64   `json:"amount" api:"required"`
	Quantity  float64   `json:"quantity" api:"required"`
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	UnitPrice float64   `json:"unit_price" api:"required"`
	InvoiceID string    `json:"invoice_id" api:"nullable" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Amount      respjson.Field
		Quantity    respjson.Field
		Timestamp   respjson.Field
		UnitPrice   respjson.Field
		InvoiceID   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SchedulePointInTimeScheduleItem) RawJSON() string { return r.JSON.raw }
func (r *SchedulePointInTimeScheduleItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SpendThresholdConfiguration struct {
	Commit BaseThresholdCommit `json:"commit" api:"required"`
	// When set to false, the contract will not be evaluated against the
	// threshold_amount. Toggling to true will result an immediate evaluation,
	// regardless of prior state.
	IsEnabled         bool              `json:"is_enabled" api:"required"`
	PaymentGateConfig PaymentGateConfig `json:"payment_gate_config" api:"required"`
	// Specify the threshold amount for the contract. Each time the contract's usage
	// hits this amount, a threshold charge will be initiated.
	ThresholdAmount       float64                                          `json:"threshold_amount" api:"required"`
	DiscountConfiguration SpendThresholdConfigurationDiscountConfiguration `json:"discount_configuration"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Commit                respjson.Field
		IsEnabled             respjson.Field
		PaymentGateConfig     respjson.Field
		ThresholdAmount       respjson.Field
		DiscountConfiguration respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpendThresholdConfiguration) RawJSON() string { return r.JSON.raw }
func (r *SpendThresholdConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SpendThresholdConfiguration to a
// SpendThresholdConfigurationParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SpendThresholdConfigurationParam.Overrides()
func (r SpendThresholdConfiguration) ToParam() SpendThresholdConfigurationParam {
	return param.Override[SpendThresholdConfigurationParam](json.RawMessage(r.RawJSON()))
}

type SpendThresholdConfigurationDiscountConfiguration struct {
	// The fraction of the original amount that the customer pays after applying the
	// discount. For example, 0.85 means the customer pays 85% of the original amount
	// (a 15% discount).
	PaymentFraction float64 `json:"payment_fraction" api:"required"`
	// If provided, the discount stops applying once the spend tracker has accumulated
	// this much spend in the billing period.
	Cap SpendThresholdConfigurationDiscountConfigurationCap `json:"cap"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PaymentFraction respjson.Field
		Cap             respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpendThresholdConfigurationDiscountConfiguration) RawJSON() string { return r.JSON.raw }
func (r *SpendThresholdConfigurationDiscountConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// If provided, the discount stops applying once the spend tracker has accumulated
// this much spend in the billing period.
type SpendThresholdConfigurationDiscountConfigurationCap struct {
	// Accumulated spend ceiling above which the discount stops applying.
	Amount float64 `json:"amount" api:"required"`
	// Alias of the spend tracker this cap is measured against.
	SpendTrackerAlias string `json:"spend_tracker_alias" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount            respjson.Field
		SpendTrackerAlias respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpendThresholdConfigurationDiscountConfigurationCap) RawJSON() string { return r.JSON.raw }
func (r *SpendThresholdConfigurationDiscountConfigurationCap) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Commit, IsEnabled, PaymentGateConfig, ThresholdAmount are
// required.
type SpendThresholdConfigurationParam struct {
	Commit BaseThresholdCommitParam `json:"commit,omitzero" api:"required"`
	// When set to false, the contract will not be evaluated against the
	// threshold_amount. Toggling to true will result an immediate evaluation,
	// regardless of prior state.
	IsEnabled         bool                   `json:"is_enabled" api:"required"`
	PaymentGateConfig PaymentGateConfigParam `json:"payment_gate_config,omitzero" api:"required"`
	// Specify the threshold amount for the contract. Each time the contract's usage
	// hits this amount, a threshold charge will be initiated.
	ThresholdAmount       float64                                               `json:"threshold_amount" api:"required"`
	DiscountConfiguration SpendThresholdConfigurationDiscountConfigurationParam `json:"discount_configuration,omitzero"`
	paramObj
}

func (r SpendThresholdConfigurationParam) MarshalJSON() (data []byte, err error) {
	type shadow SpendThresholdConfigurationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SpendThresholdConfigurationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property PaymentFraction is required.
type SpendThresholdConfigurationDiscountConfigurationParam struct {
	// The fraction of the original amount that the customer pays after applying the
	// discount. For example, 0.85 means the customer pays 85% of the original amount
	// (a 15% discount).
	PaymentFraction float64 `json:"payment_fraction" api:"required"`
	// If provided, the discount stops applying once the spend tracker has accumulated
	// this much spend in the billing period.
	Cap SpendThresholdConfigurationDiscountConfigurationCapParam `json:"cap,omitzero"`
	paramObj
}

func (r SpendThresholdConfigurationDiscountConfigurationParam) MarshalJSON() (data []byte, err error) {
	type shadow SpendThresholdConfigurationDiscountConfigurationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SpendThresholdConfigurationDiscountConfigurationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// If provided, the discount stops applying once the spend tracker has accumulated
// this much spend in the billing period.
//
// The properties Amount, SpendTrackerAlias are required.
type SpendThresholdConfigurationDiscountConfigurationCapParam struct {
	// Accumulated spend ceiling above which the discount stops applying.
	Amount float64 `json:"amount" api:"required"`
	// Alias of the spend tracker this cap is measured against.
	SpendTrackerAlias string `json:"spend_tracker_alias" api:"required"`
	paramObj
}

func (r SpendThresholdConfigurationDiscountConfigurationCapParam) MarshalJSON() (data []byte, err error) {
	type shadow SpendThresholdConfigurationDiscountConfigurationCapParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SpendThresholdConfigurationDiscountConfigurationCapParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SpendThresholdConfigurationV2 struct {
	Commit BaseThresholdCommit `json:"commit" api:"required"`
	// When set to false, the contract will not be evaluated against the
	// threshold_amount. Toggling to true will result an immediate evaluation,
	// regardless of prior state.
	IsEnabled         bool                `json:"is_enabled" api:"required"`
	PaymentGateConfig PaymentGateConfigV2 `json:"payment_gate_config" api:"required"`
	// Specify the threshold amount for the contract. Each time the contract's usage
	// hits this amount, a threshold charge will be initiated.
	ThresholdAmount       float64                                            `json:"threshold_amount" api:"required"`
	DiscountConfiguration SpendThresholdConfigurationV2DiscountConfiguration `json:"discount_configuration"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Commit                respjson.Field
		IsEnabled             respjson.Field
		PaymentGateConfig     respjson.Field
		ThresholdAmount       respjson.Field
		DiscountConfiguration respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpendThresholdConfigurationV2) RawJSON() string { return r.JSON.raw }
func (r *SpendThresholdConfigurationV2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SpendThresholdConfigurationV2 to a
// SpendThresholdConfigurationV2Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SpendThresholdConfigurationV2Param.Overrides()
func (r SpendThresholdConfigurationV2) ToParam() SpendThresholdConfigurationV2Param {
	return param.Override[SpendThresholdConfigurationV2Param](json.RawMessage(r.RawJSON()))
}

type SpendThresholdConfigurationV2DiscountConfiguration struct {
	// The fraction of the original amount that the customer pays after applying the
	// discount. For example, 0.85 means the customer pays 85% of the original amount
	// (a 15% discount).
	PaymentFraction float64 `json:"payment_fraction" api:"required"`
	// If provided, the discount stops applying once the spend tracker has accumulated
	// this much spend in the billing period.
	Cap SpendThresholdConfigurationV2DiscountConfigurationCap `json:"cap"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PaymentFraction respjson.Field
		Cap             respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpendThresholdConfigurationV2DiscountConfiguration) RawJSON() string { return r.JSON.raw }
func (r *SpendThresholdConfigurationV2DiscountConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// If provided, the discount stops applying once the spend tracker has accumulated
// this much spend in the billing period.
type SpendThresholdConfigurationV2DiscountConfigurationCap struct {
	// Accumulated spend ceiling above which the discount stops applying.
	Amount float64 `json:"amount" api:"required"`
	// Alias of the spend tracker this cap is measured against.
	SpendTrackerAlias string `json:"spend_tracker_alias" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount            respjson.Field
		SpendTrackerAlias respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpendThresholdConfigurationV2DiscountConfigurationCap) RawJSON() string { return r.JSON.raw }
func (r *SpendThresholdConfigurationV2DiscountConfigurationCap) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Commit, IsEnabled, PaymentGateConfig, ThresholdAmount are
// required.
type SpendThresholdConfigurationV2Param struct {
	Commit BaseThresholdCommitParam `json:"commit,omitzero" api:"required"`
	// When set to false, the contract will not be evaluated against the
	// threshold_amount. Toggling to true will result an immediate evaluation,
	// regardless of prior state.
	IsEnabled         bool                     `json:"is_enabled" api:"required"`
	PaymentGateConfig PaymentGateConfigV2Param `json:"payment_gate_config,omitzero" api:"required"`
	// Specify the threshold amount for the contract. Each time the contract's usage
	// hits this amount, a threshold charge will be initiated.
	ThresholdAmount       float64                                                 `json:"threshold_amount" api:"required"`
	DiscountConfiguration SpendThresholdConfigurationV2DiscountConfigurationParam `json:"discount_configuration,omitzero"`
	paramObj
}

func (r SpendThresholdConfigurationV2Param) MarshalJSON() (data []byte, err error) {
	type shadow SpendThresholdConfigurationV2Param
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SpendThresholdConfigurationV2Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property PaymentFraction is required.
type SpendThresholdConfigurationV2DiscountConfigurationParam struct {
	// The fraction of the original amount that the customer pays after applying the
	// discount. For example, 0.85 means the customer pays 85% of the original amount
	// (a 15% discount).
	PaymentFraction float64 `json:"payment_fraction" api:"required"`
	// If provided, the discount stops applying once the spend tracker has accumulated
	// this much spend in the billing period.
	Cap SpendThresholdConfigurationV2DiscountConfigurationCapParam `json:"cap,omitzero"`
	paramObj
}

func (r SpendThresholdConfigurationV2DiscountConfigurationParam) MarshalJSON() (data []byte, err error) {
	type shadow SpendThresholdConfigurationV2DiscountConfigurationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SpendThresholdConfigurationV2DiscountConfigurationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// If provided, the discount stops applying once the spend tracker has accumulated
// this much spend in the billing period.
//
// The properties Amount, SpendTrackerAlias are required.
type SpendThresholdConfigurationV2DiscountConfigurationCapParam struct {
	// Accumulated spend ceiling above which the discount stops applying.
	Amount float64 `json:"amount" api:"required"`
	// Alias of the spend tracker this cap is measured against.
	SpendTrackerAlias string `json:"spend_tracker_alias" api:"required"`
	paramObj
}

func (r SpendThresholdConfigurationV2DiscountConfigurationCapParam) MarshalJSON() (data []byte, err error) {
	type shadow SpendThresholdConfigurationV2DiscountConfigurationCapParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SpendThresholdConfigurationV2DiscountConfigurationCapParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Subscription struct {
	// Previous, current, and next billing periods for the subscription.
	BillingPeriods SubscriptionBillingPeriods `json:"billing_periods" api:"required"`
	// Any of "ADVANCE", "ARREARS".
	CollectionSchedule SubscriptionCollectionSchedule `json:"collection_schedule" api:"required"`
	CreatedAt          time.Time                      `json:"created_at" api:"required" format:"date-time"`
	Proration          SubscriptionProration          `json:"proration" api:"required"`
	// Determines how the subscription's quantity is controlled. Defaults to
	// QUANTITY_ONLY. **QUANTITY_ONLY**: The subscription quantity is specified
	// directly on the subscription. `initial_quantity` must be provided with this
	// option. Compatible with recurring commits/credits that use POOLED allocation.
	// **SEAT_BASED**: Use when you want to pass specific seat identifiers (e.g. add
	// user_123) to increment and decrement a subscription quantity, rather than
	// directly providing the quantity. You must use a **SEAT_BASED** subscription to
	// use a linked recurring credit with an allocation per seat. `seat_config` must be
	// provided with this option.
	//
	// Any of "SEAT_BASED", "QUANTITY_ONLY".
	QuantityManagementMode SubscriptionQuantityManagementMode `json:"quantity_management_mode" api:"required"`
	// List of quantity schedule items for the subscription. Only includes the current
	// quantity and future quantity changes.
	QuantitySchedule   []SubscriptionQuantitySchedule `json:"quantity_schedule" api:"required"`
	StartingAt         time.Time                      `json:"starting_at" api:"required" format:"date-time"`
	SubscriptionRate   SubscriptionSubscriptionRate   `json:"subscription_rate" api:"required"`
	ID                 string                         `json:"id" format:"uuid"`
	BillingCycleConfig SubscriptionBillingCycleConfig `json:"billing_cycle_config"`
	// If provided, the subscription's price will be in terms of this custom pricing
	// unit instead of the fiat currency.
	CustomCreditTypeID string `json:"custom_credit_type_id" format:"uuid"`
	// Custom fields to be added eg. { "key1": "value1", "key2": "value2" }
	CustomFields      map[string]string             `json:"custom_fields"`
	Description       string                        `json:"description"`
	EndingBefore      time.Time                     `json:"ending_before" format:"date-time"`
	FiatCreditTypeID  string                        `json:"fiat_credit_type_id" format:"uuid"`
	Name              string                        `json:"name"`
	PaidQuantity      float64                       `json:"paid_quantity"`
	PaymentGateConfig SubscriptionPaymentGateConfig `json:"payment_gate_config"`
	// Custom fields from the subscription product referenced by
	// `subscription_rate.product`. These are distinct from the subscription instance's
	// `custom_fields`.
	ProductCustomFields map[string]string      `json:"product_custom_fields"`
	SeatConfig          SubscriptionSeatConfig `json:"seat_config"`
	// Any of "NOT_STARTED", "INCOMPLETE", "ACTIVE", "UNPAID", "ENDED".
	Status SubscriptionStatus `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BillingPeriods         respjson.Field
		CollectionSchedule     respjson.Field
		CreatedAt              respjson.Field
		Proration              respjson.Field
		QuantityManagementMode respjson.Field
		QuantitySchedule       respjson.Field
		StartingAt             respjson.Field
		SubscriptionRate       respjson.Field
		ID                     respjson.Field
		BillingCycleConfig     respjson.Field
		CustomCreditTypeID     respjson.Field
		CustomFields           respjson.Field
		Description            respjson.Field
		EndingBefore           respjson.Field
		FiatCreditTypeID       respjson.Field
		Name                   respjson.Field
		PaidQuantity           respjson.Field
		PaymentGateConfig      respjson.Field
		ProductCustomFields    respjson.Field
		SeatConfig             respjson.Field
		Status                 respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Subscription) RawJSON() string { return r.JSON.raw }
func (r *Subscription) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Previous, current, and next billing periods for the subscription.
type SubscriptionBillingPeriods struct {
	Current  SubscriptionBillingPeriodsCurrent  `json:"current"`
	Next     SubscriptionBillingPeriodsNext     `json:"next"`
	Previous SubscriptionBillingPeriodsPrevious `json:"previous"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Current     respjson.Field
		Next        respjson.Field
		Previous    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SubscriptionBillingPeriods) RawJSON() string { return r.JSON.raw }
func (r *SubscriptionBillingPeriods) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SubscriptionBillingPeriodsCurrent struct {
	EndingBefore time.Time `json:"ending_before" api:"required" format:"date-time"`
	StartingAt   time.Time `json:"starting_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndingBefore respjson.Field
		StartingAt   respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SubscriptionBillingPeriodsCurrent) RawJSON() string { return r.JSON.raw }
func (r *SubscriptionBillingPeriodsCurrent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SubscriptionBillingPeriodsNext struct {
	EndingBefore time.Time `json:"ending_before" api:"required" format:"date-time"`
	StartingAt   time.Time `json:"starting_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndingBefore respjson.Field
		StartingAt   respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SubscriptionBillingPeriodsNext) RawJSON() string { return r.JSON.raw }
func (r *SubscriptionBillingPeriodsNext) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SubscriptionBillingPeriodsPrevious struct {
	EndingBefore time.Time `json:"ending_before" api:"required" format:"date-time"`
	StartingAt   time.Time `json:"starting_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndingBefore respjson.Field
		StartingAt   respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SubscriptionBillingPeriodsPrevious) RawJSON() string { return r.JSON.raw }
func (r *SubscriptionBillingPeriodsPrevious) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SubscriptionCollectionSchedule string

const (
	SubscriptionCollectionScheduleAdvance SubscriptionCollectionSchedule = "ADVANCE"
	SubscriptionCollectionScheduleArrears SubscriptionCollectionSchedule = "ARREARS"
)

type SubscriptionProration struct {
	// Any of "BILL_IMMEDIATELY", "BILL_ON_NEXT_COLLECTION_DATE".
	InvoiceBehavior string                        `json:"invoice_behavior" api:"required"`
	IsProrated      bool                          `json:"is_prorated" api:"required"`
	Rounding        SubscriptionProrationRounding `json:"rounding"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InvoiceBehavior respjson.Field
		IsProrated      respjson.Field
		Rounding        respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SubscriptionProration) RawJSON() string { return r.JSON.raw }
func (r *SubscriptionProration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SubscriptionProrationRounding struct {
	// Number of decimal places to round to. Applied directly to the stored monetary
	// representation. Negative values round to powers of 10 (e.g., -2 rounds to
	// nearest 100 in the stored unit. For USD, this means rounding to the nearest
	// dollar).
	DecimalPlaces float64 `json:"decimal_places" api:"required"`
	// Any of "HALF_UP", "FLOOR", "CEILING".
	RoundingMethod string `json:"rounding_method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DecimalPlaces  respjson.Field
		RoundingMethod respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SubscriptionProrationRounding) RawJSON() string { return r.JSON.raw }
func (r *SubscriptionProrationRounding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Determines how the subscription's quantity is controlled. Defaults to
// QUANTITY_ONLY. **QUANTITY_ONLY**: The subscription quantity is specified
// directly on the subscription. `initial_quantity` must be provided with this
// option. Compatible with recurring commits/credits that use POOLED allocation.
// **SEAT_BASED**: Use when you want to pass specific seat identifiers (e.g. add
// user_123) to increment and decrement a subscription quantity, rather than
// directly providing the quantity. You must use a **SEAT_BASED** subscription to
// use a linked recurring credit with an allocation per seat. `seat_config` must be
// provided with this option.
type SubscriptionQuantityManagementMode string

const (
	SubscriptionQuantityManagementModeSeatBased    SubscriptionQuantityManagementMode = "SEAT_BASED"
	SubscriptionQuantityManagementModeQuantityOnly SubscriptionQuantityManagementMode = "QUANTITY_ONLY"
)

type SubscriptionQuantitySchedule struct {
	Quantity     float64   `json:"quantity" api:"required"`
	StartingAt   time.Time `json:"starting_at" api:"required" format:"date-time"`
	EndingBefore time.Time `json:"ending_before" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Quantity     respjson.Field
		StartingAt   respjson.Field
		EndingBefore respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SubscriptionQuantitySchedule) RawJSON() string { return r.JSON.raw }
func (r *SubscriptionQuantitySchedule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SubscriptionSubscriptionRate struct {
	// Any of "MONTHLY", "QUARTERLY", "SEMI_ANNUAL", "ANNUAL", "WEEKLY".
	BillingFrequency string                              `json:"billing_frequency" api:"required"`
	Product          SubscriptionSubscriptionRateProduct `json:"product" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BillingFrequency respjson.Field
		Product          respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SubscriptionSubscriptionRate) RawJSON() string { return r.JSON.raw }
func (r *SubscriptionSubscriptionRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SubscriptionSubscriptionRateProduct struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SubscriptionSubscriptionRateProduct) RawJSON() string { return r.JSON.raw }
func (r *SubscriptionSubscriptionRateProduct) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SubscriptionBillingCycleConfig struct {
	// The date this subscription's billing cycle is anchored to.
	AnchorDate time.Time `json:"anchor_date" api:"required" format:"date-time"`
	// Controls whether this subscription consolidates onto usage invoices or gets its
	// own scheduled invoice.
	//
	// Any of "ON_SCHEDULED_INVOICE", "ON_USAGE_INVOICE".
	InvoicePlacement string `json:"invoice_placement" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AnchorDate       respjson.Field
		InvoicePlacement respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SubscriptionBillingCycleConfig) RawJSON() string { return r.JSON.raw }
func (r *SubscriptionBillingCycleConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SubscriptionPaymentGateConfig struct {
	// Successful Stripe payment gates access to the subscription.
	//
	// Any of "STRIPE".
	PaymentGateType string `json:"payment_gate_type" api:"required"`
	// Determines whether Stripe calculates tax for the payment-gated subscription.
	//
	// Any of "NONE", "STRIPE".
	TaxType string `json:"tax_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PaymentGateType respjson.Field
		TaxType         respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SubscriptionPaymentGateConfig) RawJSON() string { return r.JSON.raw }
func (r *SubscriptionPaymentGateConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SubscriptionSeatConfig struct {
	// The property name, sent on usage events, that identifies the seat ID associated
	// with the usage event. For example, the property name might be seat_id or
	// user_id. The property must be set as a group key on billable metrics and a
	// presentation/pricing group key on contract products. This allows linked
	// recurring credits with an allocation per seat to be consumed by only one seat's
	// usage.
	SeatGroupKey string `json:"seat_group_key" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SeatGroupKey respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SubscriptionSeatConfig) RawJSON() string { return r.JSON.raw }
func (r *SubscriptionSeatConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SubscriptionStatus string

const (
	SubscriptionStatusNotStarted SubscriptionStatus = "NOT_STARTED"
	SubscriptionStatusIncomplete SubscriptionStatus = "INCOMPLETE"
	SubscriptionStatusActive     SubscriptionStatus = "ACTIVE"
	SubscriptionStatusUnpaid     SubscriptionStatus = "UNPAID"
	SubscriptionStatusEnded      SubscriptionStatus = "ENDED"
)

type Tier struct {
	Price float64 `json:"price" api:"required"`
	Size  float64 `json:"size"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Price       respjson.Field
		Size        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Tier) RawJSON() string { return r.JSON.raw }
func (r *Tier) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this Tier to a TierParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TierParam.Overrides()
func (r Tier) ToParam() TierParam {
	return param.Override[TierParam](json.RawMessage(r.RawJSON()))
}

// The property Price is required.
type TierParam struct {
	Price float64            `json:"price" api:"required"`
	Size  param.Opt[float64] `json:"size,omitzero"`
	paramObj
}

func (r TierParam) MarshalJSON() (data []byte, err error) {
	type shadow TierParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TierParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type UpdateBaseThresholdCommit struct {
	Description string `json:"description"`
	// Specify the name of the line item for the threshold charge. If left blank, it
	// will default to the commit product name.
	Name string `json:"name"`
	// The priority of the commit, used to determine drawdown order. Lower priority
	// commits are consumed first. Defaults to 100 if not specified. On updates, set to
	// null to clear a previously configured priority.
	Priority float64 `json:"priority" api:"nullable"`
	// The commit product that will be used to generate the line item for commit
	// payment.
	ProductID string `json:"product_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Name        respjson.Field
		Priority    respjson.Field
		ProductID   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UpdateBaseThresholdCommit) RawJSON() string { return r.JSON.raw }
func (r *UpdateBaseThresholdCommit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this UpdateBaseThresholdCommit to a
// UpdateBaseThresholdCommitParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// UpdateBaseThresholdCommitParam.Overrides()
func (r UpdateBaseThresholdCommit) ToParam() UpdateBaseThresholdCommitParam {
	return param.Override[UpdateBaseThresholdCommitParam](json.RawMessage(r.RawJSON()))
}

type UpdateBaseThresholdCommitParam struct {
	// The priority of the commit, used to determine drawdown order. Lower priority
	// commits are consumed first. Defaults to 100 if not specified. On updates, set to
	// null to clear a previously configured priority.
	Priority    param.Opt[float64] `json:"priority,omitzero"`
	Description param.Opt[string]  `json:"description,omitzero"`
	// Specify the name of the line item for the threshold charge. If left blank, it
	// will default to the commit product name.
	Name param.Opt[string] `json:"name,omitzero"`
	// The commit product that will be used to generate the line item for commit
	// payment.
	ProductID param.Opt[string] `json:"product_id,omitzero"`
	paramObj
}

func (r UpdateBaseThresholdCommitParam) MarshalJSON() (data []byte, err error) {
	type shadow UpdateBaseThresholdCommitParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *UpdateBaseThresholdCommitParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
