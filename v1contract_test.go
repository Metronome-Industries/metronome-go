// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package metronome_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Metronome-Industries/metronome-go/v3"
	"github.com/Metronome-Industries/metronome-go/v3/internal/testutil"
	"github.com/Metronome-Industries/metronome-go/v3/option"
	"github.com/Metronome-Industries/metronome-go/v3/shared"
)

func TestV1ContractNewWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.New(context.TODO(), metronome.V1ContractNewParams{
		CustomerID:            "13117714-3f05-48e5-a6e9-a66093f13b4d",
		StartingAt:            time.Now(),
		AllowSubhourAlignment: metronome.Bool(true),
		BillingProviderConfiguration: metronome.V1ContractNewParamsBillingProviderConfiguration{
			BillingProvider:                "stripe",
			BillingProviderConfigurationID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			DeliveryMethod:                 "direct_to_billing_provider",
		},
		Commits: []metronome.V1ContractNewParamsCommit{{
			ProductID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			Type:      "PREPAID",
			AccessSchedule: metronome.V1ContractNewParamsCommitAccessSchedule{
				ScheduleItems: []metronome.V1ContractNewParamsCommitAccessScheduleScheduleItem{{
					Amount:       0,
					EndingBefore: time.Now(),
					StartingAt:   time.Now(),
				}},
				AccessType:   "SPEND",
				CreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			},
			Amount:                metronome.Float(0),
			ApplicableProductIDs:  []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
			ApplicableProductTags: []string{"string"},
			CustomFields: map[string]string{
				"foo": "string",
			},
			Description: metronome.String("description"),
			HierarchyConfiguration: shared.CommitHierarchyConfigurationParam{
				ChildAccess: shared.CommitHierarchyConfigurationChildAccessUnionParam{
					OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll: &shared.CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam{
						Type: "ALL",
					},
				},
			},
			InvoiceSchedule: metronome.V1ContractNewParamsCommitInvoiceSchedule{
				CreditTypeID:                 metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				DoNotInvoice:                 metronome.Bool(true),
				QuantityToFiatConversionRate: metronome.Float(0),
				RecurringSchedule: metronome.V1ContractNewParamsCommitInvoiceScheduleRecurringSchedule{
					AmountDistribution: "DIVIDED",
					EndingBefore:       time.Now(),
					Frequency:          "MONTHLY",
					StartingAt:         time.Now(),
					Amount:             metronome.Float(0),
					Quantity:           metronome.Float(0),
					UnitPrice:          metronome.Float(0),
				},
				ScheduleItems: []metronome.V1ContractNewParamsCommitInvoiceScheduleScheduleItem{{
					Timestamp: time.Now(),
					Amount:    metronome.Float(0),
					Quantity:  metronome.Float(0),
					UnitPrice: metronome.Float(0),
				}},
			},
			Name:                 metronome.String("x"),
			NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
			Priority:             metronome.Float(0),
			RateType:             "COMMIT_RATE",
			RolloverFraction:     metronome.Float(0),
			Specifiers: []shared.CommitSpecifierInputParam{{
				PresentationGroupValues: map[string]string{
					"foo": "string",
				},
				PricingGroupValues: map[string]string{
					"foo": "string",
				},
				ProductID:   metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				ProductTags: []string{"string"},
			}},
			SpendTrackerAttributes: metronome.V1ContractNewParamsCommitSpendTrackerAttributes{
				CountsAsDiscounted: true,
			},
			TemporaryID: metronome.String("temporary_id"),
		}},
		Credits: []metronome.V1ContractNewParamsCredit{{
			AccessSchedule: metronome.V1ContractNewParamsCreditAccessSchedule{
				ScheduleItems: []metronome.V1ContractNewParamsCreditAccessScheduleScheduleItem{{
					Amount:       0,
					EndingBefore: time.Now(),
					StartingAt:   time.Now(),
				}},
				AccessType:   "SPEND",
				CreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			},
			ProductID:             "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			ApplicableProductIDs:  []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
			ApplicableProductTags: []string{"string"},
			CustomFields: map[string]string{
				"foo": "string",
			},
			Description: metronome.String("description"),
			HierarchyConfiguration: shared.CommitHierarchyConfigurationParam{
				ChildAccess: shared.CommitHierarchyConfigurationChildAccessUnionParam{
					OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll: &shared.CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam{
						Type: "ALL",
					},
				},
			},
			Name:                 metronome.String("x"),
			NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
			Priority:             metronome.Float(0),
			RateType:             "COMMIT_RATE",
			RolloverFraction:     metronome.Float(0),
			Specifiers: []shared.CommitSpecifierInputParam{{
				PresentationGroupValues: map[string]string{
					"foo": "string",
				},
				PricingGroupValues: map[string]string{
					"foo": "string",
				},
				ProductID:   metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				ProductTags: []string{"string"},
			}},
		}},
		CustomFields: map[string]string{
			"foo": "string",
		},
		Discounts: []metronome.V1ContractNewParamsDiscount{{
			ProductID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			Schedule: metronome.V1ContractNewParamsDiscountSchedule{
				CreditTypeID:                 metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				DoNotInvoice:                 metronome.Bool(true),
				QuantityToFiatConversionRate: metronome.Float(0),
				RecurringSchedule: metronome.V1ContractNewParamsDiscountScheduleRecurringSchedule{
					AmountDistribution: "DIVIDED",
					EndingBefore:       time.Now(),
					Frequency:          "MONTHLY",
					StartingAt:         time.Now(),
					Amount:             metronome.Float(0),
					Quantity:           metronome.Float(0),
					UnitPrice:          metronome.Float(0),
				},
				ScheduleItems: []metronome.V1ContractNewParamsDiscountScheduleScheduleItem{{
					Timestamp: time.Now(),
					Amount:    metronome.Float(0),
					Quantity:  metronome.Float(0),
					UnitPrice: metronome.Float(0),
				}},
			},
			CustomFields: map[string]string{
				"foo": "string",
			},
			Name:                 metronome.String("x"),
			NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
		}},
		EndingBefore: metronome.Time(time.Now()),
		HierarchyConfiguration: metronome.V1ContractNewParamsHierarchyConfiguration{
			Parent: metronome.V1ContractNewParamsHierarchyConfigurationParent{
				ContractID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
				CustomerID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			},
			ParentBehavior: metronome.V1ContractNewParamsHierarchyConfigurationParentBehavior{
				InvoiceConsolidationType: "CONCATENATE",
			},
			Payer:                  "SELF",
			UsageStatementBehavior: "CONSOLIDATE",
		},
		MultiplierOverridePrioritization: metronome.V1ContractNewParamsMultiplierOverridePrioritizationLowestMultiplier,
		Name:                             metronome.String("name"),
		NetPaymentTermsDays:              metronome.Float(0),
		NetsuiteSalesOrderID:             metronome.String("netsuite_sales_order_id"),
		ContractOverrides: []metronome.V1ContractNewParamsOverride{{
			StartingAt:            time.Now(),
			ApplicableProductTags: []string{"string"},
			EndingBefore:          metronome.Time(time.Now()),
			Entitled:              metronome.Bool(true),
			IsCommitSpecific:      metronome.Bool(true),
			Multiplier:            metronome.Float(0),
			OverrideSpecifiers: []metronome.V1ContractNewParamsOverrideOverrideSpecifier{{
				AnyCommitOrCreditIDs: []string{"string"},
				BillingFrequency:     "MONTHLY",
				CommitIDs:            []string{"string"},
				PresentationGroupValues: map[string]string{
					"foo": "string",
				},
				PricingGroupValues: map[string]string{
					"foo": "string",
				},
				ProductID:          metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				ProductTags:        []string{"string"},
				RecurringCommitIDs: []string{"string"},
			}},
			OverwriteRate: metronome.V1ContractNewParamsOverrideOverwriteRate{
				RateType:     "FLAT",
				CreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				CustomRate: map[string]any{
					"foo": "bar",
				},
				IsProrated: metronome.Bool(true),
				Price:      metronome.Float(0),
				Quantity:   metronome.Float(0),
				Tiers: []shared.TierParam{{
					Price: 0,
					Size:  metronome.Float(0),
				}},
			},
			Priority:  metronome.Float(0),
			ProductID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			Target:    "COMMIT_RATE",
			Tiers: []metronome.V1ContractNewParamsOverrideTier{{
				Multiplier: 0,
				Size:       metronome.Float(0),
			}},
			Type: "OVERWRITE",
		}},
		PackageAlias: metronome.String("package_alias"),
		PackageCustomizations: metronome.V1ContractNewParamsPackageCustomizations{
			AddCommits: []metronome.V1ContractNewParamsPackageCustomizationsAddCommit{{
				ProductID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
				Type:      "PREPAID",
				AccessSchedule: metronome.V1ContractNewParamsPackageCustomizationsAddCommitAccessSchedule{
					ScheduleItems: []metronome.V1ContractNewParamsPackageCustomizationsAddCommitAccessScheduleScheduleItem{{
						Amount:       0,
						EndingBefore: time.Now(),
						StartingAt:   time.Now(),
					}},
					AccessType:   "SPEND",
					CreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				},
				Amount:                metronome.Float(0),
				ApplicableProductIDs:  []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
				ApplicableProductTags: []string{"string"},
				CustomFields: map[string]string{
					"foo": "string",
				},
				Description: metronome.String("description"),
				HierarchyConfiguration: shared.CommitHierarchyConfigurationParam{
					ChildAccess: shared.CommitHierarchyConfigurationChildAccessUnionParam{
						OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll: &shared.CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam{
							Type: "ALL",
						},
					},
				},
				InvoiceSchedule: metronome.V1ContractNewParamsPackageCustomizationsAddCommitInvoiceSchedule{
					CreditTypeID:                 metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
					DoNotInvoice:                 metronome.Bool(true),
					QuantityToFiatConversionRate: metronome.Float(0),
					RecurringSchedule: metronome.V1ContractNewParamsPackageCustomizationsAddCommitInvoiceScheduleRecurringSchedule{
						AmountDistribution: "DIVIDED",
						EndingBefore:       time.Now(),
						Frequency:          "MONTHLY",
						StartingAt:         time.Now(),
						Amount:             metronome.Float(0),
						Quantity:           metronome.Float(0),
						UnitPrice:          metronome.Float(0),
					},
					ScheduleItems: []metronome.V1ContractNewParamsPackageCustomizationsAddCommitInvoiceScheduleScheduleItem{{
						Timestamp: time.Now(),
						Amount:    metronome.Float(0),
						Quantity:  metronome.Float(0),
						UnitPrice: metronome.Float(0),
					}},
				},
				Name:                 metronome.String("x"),
				NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
				Priority:             metronome.Float(0),
				RateType:             "COMMIT_RATE",
				RolloverFraction:     metronome.Float(0),
				Specifiers: []shared.CommitSpecifierInputParam{{
					PresentationGroupValues: map[string]string{
						"foo": "string",
					},
					PricingGroupValues: map[string]string{
						"foo": "string",
					},
					ProductID:   metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
					ProductTags: []string{"string"},
				}},
				SpendTrackerAttributes: metronome.V1ContractNewParamsPackageCustomizationsAddCommitSpendTrackerAttributes{
					CountsAsDiscounted: true,
				},
				TemporaryID: metronome.String("temporary_id"),
			}},
			AddCredits: []metronome.V1ContractNewParamsPackageCustomizationsAddCredit{{
				AccessSchedule: metronome.V1ContractNewParamsPackageCustomizationsAddCreditAccessSchedule{
					ScheduleItems: []metronome.V1ContractNewParamsPackageCustomizationsAddCreditAccessScheduleScheduleItem{{
						Amount:       0,
						EndingBefore: time.Now(),
						StartingAt:   time.Now(),
					}},
					AccessType:   "SPEND",
					CreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				},
				ProductID:             "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
				ApplicableProductIDs:  []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
				ApplicableProductTags: []string{"string"},
				CustomFields: map[string]string{
					"foo": "string",
				},
				Description: metronome.String("description"),
				HierarchyConfiguration: shared.CommitHierarchyConfigurationParam{
					ChildAccess: shared.CommitHierarchyConfigurationChildAccessUnionParam{
						OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll: &shared.CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam{
							Type: "ALL",
						},
					},
				},
				Name:                 metronome.String("x"),
				NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
				Priority:             metronome.Float(0),
				RateType:             "COMMIT_RATE",
				RolloverFraction:     metronome.Float(0),
				Specifiers: []shared.CommitSpecifierInputParam{{
					PresentationGroupValues: map[string]string{
						"foo": "string",
					},
					PricingGroupValues: map[string]string{
						"foo": "string",
					},
					ProductID:   metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
					ProductTags: []string{"string"},
				}},
			}},
			AddOverrides: []metronome.V1ContractNewParamsPackageCustomizationsAddOverride{{
				StartingAt:            time.Now(),
				ApplicableProductTags: []string{"string"},
				EndingBefore:          metronome.Time(time.Now()),
				Entitled:              metronome.Bool(true),
				IsCommitSpecific:      metronome.Bool(true),
				Multiplier:            metronome.Float(0),
				OverrideSpecifiers: []metronome.V1ContractNewParamsPackageCustomizationsAddOverrideOverrideSpecifier{{
					AnyCommitOrCreditIDs: []string{"string"},
					BillingFrequency:     "MONTHLY",
					CommitIDs:            []string{"string"},
					PresentationGroupValues: map[string]string{
						"foo": "string",
					},
					PricingGroupValues: map[string]string{
						"foo": "string",
					},
					ProductID:                    metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
					ProductTags:                  []string{"string"},
					RecurringCommitIDs:           []string{"string"},
					TemplateAnyCommitOrCreditIDs: []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
					TemplateCommitIDs:            []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
					TemplateRecurringCommitIDs:   []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
				}},
				OverwriteRate: metronome.V1ContractNewParamsPackageCustomizationsAddOverrideOverwriteRate{
					RateType:     "FLAT",
					CreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
					CustomRate: map[string]any{
						"foo": "bar",
					},
					IsProrated: metronome.Bool(true),
					Price:      metronome.Float(0),
					Quantity:   metronome.Float(0),
					Tiers: []shared.TierParam{{
						Price: 0,
						Size:  metronome.Float(0),
					}},
				},
				Priority:  metronome.Float(0),
				ProductID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				Target:    "COMMIT_RATE",
				Tiers: []metronome.V1ContractNewParamsPackageCustomizationsAddOverrideTier{{
					Multiplier: 0,
					Size:       metronome.Float(0),
				}},
				Type: "OVERWRITE",
			}},
			AddRecurringCommits: []metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCommit{{
				AccessAmount: metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCommitAccessAmount{
					UnitPrice:    0,
					AccessType:   "SPEND",
					CreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
					Quantity:     metronome.Float(0),
				},
				CommitDuration: metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCommitCommitDuration{
					Value: 0,
					Unit:  "PERIODS",
				},
				Priority:              0,
				ProductID:             "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
				StartingAt:            time.Now(),
				AnchorDate:            metronome.Time(time.Now()),
				ApplicableProductIDs:  []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
				ApplicableProductTags: []string{"string"},
				CustomFields: map[string]string{
					"foo": "string",
				},
				Description:  metronome.String("description"),
				EndingBefore: metronome.Time(time.Now()),
				HierarchyConfiguration: shared.CommitHierarchyConfigurationParam{
					ChildAccess: shared.CommitHierarchyConfigurationChildAccessUnionParam{
						OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll: &shared.CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam{
							Type: "ALL",
						},
					},
				},
				InvoiceAmount: metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCommitInvoiceAmount{
					CreditTypeID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
					Quantity:     0,
					UnitPrice:    0,
				},
				Name:                 metronome.String("x"),
				NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
				Proration:            "NONE",
				ProrationRounding: metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCommitProrationRounding{
					Access: metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCommitProrationRoundingAccess{
						DecimalPlaces:  -5,
						RoundingMethod: "HALF_UP",
					},
					Invoice: metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCommitProrationRoundingInvoice{
						DecimalPlaces:  -5,
						RoundingMethod: "HALF_UP",
					},
				},
				RateType:            "COMMIT_RATE",
				RecurrenceFrequency: "MONTHLY",
				RolloverFraction:    metronome.Float(0),
				Specifiers: []shared.CommitSpecifierInputParam{{
					PresentationGroupValues: map[string]string{
						"foo": "string",
					},
					PricingGroupValues: map[string]string{
						"foo": "string",
					},
					ProductID:   metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
					ProductTags: []string{"string"},
				}},
				SubscriptionConfig: metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCommitSubscriptionConfig{
					ApplySeatIncreaseConfig: metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCommitSubscriptionConfigApplySeatIncreaseConfig{
						IsProrated: true,
					},
					AccessPolicy:              "BILLING_PERIOD_PAID",
					Allocation:                "INDIVIDUAL",
					SubscriptionID:            metronome.String("subscription_id"),
					TemplateSubscriptionAlias: metronome.String("template_subscription_alias"),
					TemplateSubscriptionID:    metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				},
				TemporaryID: metronome.String("temporary_id"),
			}},
			AddRecurringCredits: []metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCredit{{
				AccessAmount: metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCreditAccessAmount{
					UnitPrice:    0,
					AccessType:   "SPEND",
					CreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
					Quantity:     metronome.Float(0),
				},
				CommitDuration: metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCreditCommitDuration{
					Value: 0,
					Unit:  "PERIODS",
				},
				Priority:              0,
				ProductID:             "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
				StartingAt:            time.Now(),
				AnchorDate:            metronome.Time(time.Now()),
				ApplicableProductIDs:  []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
				ApplicableProductTags: []string{"string"},
				CustomFields: map[string]string{
					"foo": "string",
				},
				Description:  metronome.String("description"),
				EndingBefore: metronome.Time(time.Now()),
				HierarchyConfiguration: shared.CommitHierarchyConfigurationParam{
					ChildAccess: shared.CommitHierarchyConfigurationChildAccessUnionParam{
						OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll: &shared.CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam{
							Type: "ALL",
						},
					},
				},
				Name:                 metronome.String("x"),
				NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
				Proration:            "NONE",
				ProrationRounding: metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCreditProrationRounding{
					Access: metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCreditProrationRoundingAccess{
						DecimalPlaces:  -5,
						RoundingMethod: "HALF_UP",
					},
				},
				RateType:            "COMMIT_RATE",
				RecurrenceFrequency: "MONTHLY",
				RolloverFraction:    metronome.Float(0),
				Specifiers: []shared.CommitSpecifierInputParam{{
					PresentationGroupValues: map[string]string{
						"foo": "string",
					},
					PricingGroupValues: map[string]string{
						"foo": "string",
					},
					ProductID:   metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
					ProductTags: []string{"string"},
				}},
				SubscriptionConfig: metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCreditSubscriptionConfig{
					ApplySeatIncreaseConfig: metronome.V1ContractNewParamsPackageCustomizationsAddRecurringCreditSubscriptionConfigApplySeatIncreaseConfig{
						IsProrated: true,
					},
					AccessPolicy:              "BILLING_PERIOD_PAID",
					Allocation:                "INDIVIDUAL",
					SubscriptionID:            metronome.String("subscription_id"),
					TemplateSubscriptionAlias: metronome.String("template_subscription_alias"),
					TemplateSubscriptionID:    metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				},
				TemporaryID: metronome.String("temporary_id"),
			}},
			AddScheduledCharges: []metronome.V1ContractNewParamsPackageCustomizationsAddScheduledCharge{{
				ProductID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
				Schedule: metronome.V1ContractNewParamsPackageCustomizationsAddScheduledChargeSchedule{
					CreditTypeID:                 metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
					DoNotInvoice:                 metronome.Bool(true),
					QuantityToFiatConversionRate: metronome.Float(0),
					RecurringSchedule: metronome.V1ContractNewParamsPackageCustomizationsAddScheduledChargeScheduleRecurringSchedule{
						AmountDistribution: "DIVIDED",
						EndingBefore:       time.Now(),
						Frequency:          "MONTHLY",
						StartingAt:         time.Now(),
						Amount:             metronome.Float(0),
						Quantity:           metronome.Float(0),
						UnitPrice:          metronome.Float(0),
					},
					ScheduleItems: []metronome.V1ContractNewParamsPackageCustomizationsAddScheduledChargeScheduleScheduleItem{{
						Timestamp: time.Now(),
						Amount:    metronome.Float(0),
						Quantity:  metronome.Float(0),
						UnitPrice: metronome.Float(0),
					}},
				},
				CustomFields: map[string]string{
					"foo": "string",
				},
				Name:                 metronome.String("x"),
				NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
			}},
			AddSpendTrackers: []metronome.V1ContractNewParamsPackageCustomizationsAddSpendTracker{{
				Alias: "alias",
				ApplicableSpendSpecifiers: []metronome.V1ContractNewParamsPackageCustomizationsAddSpendTrackerApplicableSpendSpecifier{{
					Sources:    []string{"THRESHOLD_RECHARGE"},
					SpendType:  "COMMIT_PURCHASE",
					Discounted: "ANY",
				}},
				CreditTypeID:   "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
				ResetFrequency: "BILLING_PERIOD",
			}},
			AddSubscriptions: []metronome.V1ContractNewParamsPackageCustomizationsAddSubscription{{
				CollectionSchedule: "ADVANCE",
				Proration: metronome.V1ContractNewParamsPackageCustomizationsAddSubscriptionProration{
					InvoiceBehavior: "BILL_IMMEDIATELY",
					IsProrated:      metronome.Bool(true),
					Rounding: metronome.V1ContractNewParamsPackageCustomizationsAddSubscriptionProrationRounding{
						DecimalPlaces:  -5,
						RoundingMethod: "HALF_UP",
					},
				},
				SubscriptionRate: metronome.V1ContractNewParamsPackageCustomizationsAddSubscriptionSubscriptionRate{
					BillingFrequency: "MONTHLY",
					ProductID:        "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
				},
				BillingCycleConfig: metronome.V1ContractNewParamsPackageCustomizationsAddSubscriptionBillingCycleConfig{
					AnchorDate:       metronome.Time(time.Now()),
					InvoicePlacement: "ON_SCHEDULED_INVOICE",
				},
				CustomFields: map[string]string{
					"foo": "string",
				},
				Description:     metronome.String("description"),
				EndingBefore:    metronome.Time(time.Now()),
				InitialQuantity: metronome.Float(0),
				Name:            metronome.String("name"),
				PaymentGateConfig: metronome.V1ContractNewParamsPackageCustomizationsAddSubscriptionPaymentGateConfig{
					PaymentGateType: "STRIPE",
					TaxType:         "NONE",
				},
				QuantityManagementMode: "SEAT_BASED",
				SeatConfig: metronome.V1ContractNewParamsPackageCustomizationsAddSubscriptionSeatConfig{
					InitialSeatIDs:         []string{"string"},
					SeatGroupKey:           "seat_group_key",
					InitialUnassignedSeats: metronome.Float(0),
				},
				StartingAt:  metronome.Time(time.Now()),
				TemporaryID: metronome.String("temporary_id"),
			}},
			ModifyRecurringCommits: []metronome.V1ContractNewParamsPackageCustomizationsModifyRecurringCommit{{
				AnchorDate:                time.Now(),
				TemplateRecurringCommitID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			}},
			ModifyRecurringCredits: []metronome.V1ContractNewParamsPackageCustomizationsModifyRecurringCredit{{
				AnchorDate:                time.Now(),
				TemplateRecurringCreditID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			}},
			ModifySubscriptions: []metronome.V1ContractNewParamsPackageCustomizationsModifySubscription{{
				InitialQuantity:           metronome.Float(0),
				InitialSeatIDs:            []string{"string"},
				InitialUnassignedSeats:    metronome.Float(0),
				SubscriptionAnchorDate:    metronome.Time(time.Now()),
				TemplateSubscriptionAlias: metronome.String("template_subscription_alias"),
				TemplateSubscriptionID:    metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			}},
			ModifyUsageStatementSchedule: metronome.V1ContractNewParamsPackageCustomizationsModifyUsageStatementSchedule{
				BillingAnchorDate: metronome.Time(time.Now()),
			},
			SetBillingProviderConfiguration: metronome.V1ContractNewParamsPackageCustomizationsSetBillingProviderConfiguration{
				BillingProvider:                "aws_marketplace",
				BillingProviderConfigurationID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				DeliveryMethod:                 "direct_to_billing_provider",
			},
			SetPrepaidBalanceThresholdConfiguration: shared.PrepaidBalanceThresholdConfigurationParam{
				Commit: shared.PrepaidBalanceThresholdConfigurationCommitParam{
					BaseThresholdCommitParam: shared.BaseThresholdCommitParam{
						ProductID:   "product_id",
						Description: metronome.String("description"),
						Name:        metronome.String("name"),
						Priority:    metronome.Float(0),
					},
					ApplicableProductIDs:  []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
					ApplicableProductTags: []string{"string"},
					Duration: shared.PrepaidBalanceThresholdConfigurationCommitDurationParam{
						Unit:  "DAYS",
						Value: 0,
					},
					RateType:         "COMMIT_RATE",
					RolloverFraction: metronome.Float(0),
					Specifiers: []shared.CommitSpecifierInputParam{{
						PresentationGroupValues: map[string]string{
							"foo": "string",
						},
						PricingGroupValues: map[string]string{
							"foo": "string",
						},
						ProductID:   metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
						ProductTags: []string{"string"},
					}},
				},
				IsEnabled: true,
				PaymentGateConfig: shared.PaymentGateConfigParam{
					PaymentGateType: shared.PaymentGateConfigPaymentGateTypeNone,
					PrecalculatedTaxConfig: shared.PaymentGateConfigPrecalculatedTaxConfigParam{
						TaxAmount: 0,
						TaxName:   metronome.String("tax_name"),
					},
					StripeConfig: shared.PaymentGateConfigStripeConfigParam{
						PaymentType: "INVOICE",
						InvoiceMetadata: map[string]string{
							"foo": "string",
						},
					},
					TaxType: shared.PaymentGateConfigTaxTypeNone,
				},
				RechargeToAmount:   0,
				ThresholdAmount:    0,
				CustomCreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				DiscountConfiguration: shared.PrepaidBalanceThresholdConfigurationDiscountConfigurationParam{
					PaymentFraction: 0,
					Cap: shared.PrepaidBalanceThresholdConfigurationDiscountConfigurationCapParam{
						Amount:            0,
						SpendTrackerAlias: "spend_tracker_alias",
					},
				},
				ThresholdBalanceSpecifiers: []shared.PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierParam{{
					Exclude: []shared.PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeParam{{
						CustomFieldFilters: []shared.PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeCustomFieldFilterParam{{
							Entity: "Commit",
							Key:    "key",
							Value:  "value",
						}},
					}},
				}},
			},
			SetSpendThresholdConfiguration: shared.SpendThresholdConfigurationParam{
				Commit: shared.BaseThresholdCommitParam{
					ProductID:   "product_id",
					Description: metronome.String("description"),
					Name:        metronome.String("name"),
					Priority:    metronome.Float(0),
				},
				IsEnabled: true,
				PaymentGateConfig: shared.PaymentGateConfigParam{
					PaymentGateType: shared.PaymentGateConfigPaymentGateTypeNone,
					PrecalculatedTaxConfig: shared.PaymentGateConfigPrecalculatedTaxConfigParam{
						TaxAmount: 0,
						TaxName:   metronome.String("tax_name"),
					},
					StripeConfig: shared.PaymentGateConfigStripeConfigParam{
						PaymentType: "INVOICE",
						InvoiceMetadata: map[string]string{
							"foo": "string",
						},
					},
					TaxType: shared.PaymentGateConfigTaxTypeNone,
				},
				ThresholdAmount: 0,
				DiscountConfiguration: shared.SpendThresholdConfigurationDiscountConfigurationParam{
					PaymentFraction: 0,
					Cap: shared.SpendThresholdConfigurationDiscountConfigurationCapParam{
						Amount:            0,
						SpendTrackerAlias: "spend_tracker_alias",
					},
				},
			},
		},
		PackageID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
		PrepaidBalanceThresholdConfiguration: shared.PrepaidBalanceThresholdConfigurationParam{
			Commit: shared.PrepaidBalanceThresholdConfigurationCommitParam{
				BaseThresholdCommitParam: shared.BaseThresholdCommitParam{
					ProductID:   "product_id",
					Description: metronome.String("description"),
					Name:        metronome.String("name"),
					Priority:    metronome.Float(0),
				},
				ApplicableProductIDs:  []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
				ApplicableProductTags: []string{"string"},
				Duration: shared.PrepaidBalanceThresholdConfigurationCommitDurationParam{
					Unit:  "DAYS",
					Value: 0,
				},
				RateType:         "COMMIT_RATE",
				RolloverFraction: metronome.Float(0),
				Specifiers: []shared.CommitSpecifierInputParam{{
					PresentationGroupValues: map[string]string{
						"foo": "string",
					},
					PricingGroupValues: map[string]string{
						"foo": "string",
					},
					ProductID:   metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
					ProductTags: []string{"string"},
				}},
			},
			IsEnabled: true,
			PaymentGateConfig: shared.PaymentGateConfigParam{
				PaymentGateType: shared.PaymentGateConfigPaymentGateTypeNone,
				PrecalculatedTaxConfig: shared.PaymentGateConfigPrecalculatedTaxConfigParam{
					TaxAmount: 0,
					TaxName:   metronome.String("tax_name"),
				},
				StripeConfig: shared.PaymentGateConfigStripeConfigParam{
					PaymentType: "INVOICE",
					InvoiceMetadata: map[string]string{
						"foo": "string",
					},
				},
				TaxType: shared.PaymentGateConfigTaxTypeNone,
			},
			RechargeToAmount:   0,
			ThresholdAmount:    0,
			CustomCreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			DiscountConfiguration: shared.PrepaidBalanceThresholdConfigurationDiscountConfigurationParam{
				PaymentFraction: 0,
				Cap: shared.PrepaidBalanceThresholdConfigurationDiscountConfigurationCapParam{
					Amount:            0,
					SpendTrackerAlias: "spend_tracker_alias",
				},
			},
			ThresholdBalanceSpecifiers: []shared.PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierParam{{
				Exclude: []shared.PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeParam{{
					CustomFieldFilters: []shared.PrepaidBalanceThresholdConfigurationThresholdBalanceSpecifierExcludeCustomFieldFilterParam{{
						Entity: "Commit",
						Key:    "key",
						Value:  "value",
					}},
				}},
			}},
		},
		ProfessionalServices: []metronome.V1ContractNewParamsProfessionalService{{
			MaxAmount: 0,
			ProductID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			Quantity:  0,
			UnitPrice: 0,
			CustomFields: map[string]string{
				"foo": "string",
			},
			Description:          metronome.String("description"),
			NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
		}},
		RateCardAlias: metronome.String("rate_card_alias"),
		RateCardID:    metronome.String("d7abd0cd-4ae9-4db7-8676-e986a4ebd8dc"),
		RecurringCommits: []metronome.V1ContractNewParamsRecurringCommit{{
			AccessAmount: metronome.V1ContractNewParamsRecurringCommitAccessAmount{
				UnitPrice:    0,
				AccessType:   "SPEND",
				CreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				Quantity:     metronome.Float(0),
			},
			CommitDuration: metronome.V1ContractNewParamsRecurringCommitCommitDuration{
				Value: 0,
				Unit:  "PERIODS",
			},
			Priority:              0,
			ProductID:             "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			StartingAt:            time.Now(),
			AnchorDate:            metronome.Time(time.Now()),
			ApplicableProductIDs:  []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
			ApplicableProductTags: []string{"string"},
			CustomFields: map[string]string{
				"foo": "string",
			},
			Description:  metronome.String("description"),
			EndingBefore: metronome.Time(time.Now()),
			HierarchyConfiguration: shared.CommitHierarchyConfigurationParam{
				ChildAccess: shared.CommitHierarchyConfigurationChildAccessUnionParam{
					OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll: &shared.CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam{
						Type: "ALL",
					},
				},
			},
			InvoiceAmount: metronome.V1ContractNewParamsRecurringCommitInvoiceAmount{
				CreditTypeID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
				Quantity:     0,
				UnitPrice:    0,
			},
			Name:                 metronome.String("x"),
			NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
			Proration:            "NONE",
			ProrationRounding: metronome.V1ContractNewParamsRecurringCommitProrationRounding{
				Access: metronome.V1ContractNewParamsRecurringCommitProrationRoundingAccess{
					DecimalPlaces:  -5,
					RoundingMethod: "HALF_UP",
				},
				Invoice: metronome.V1ContractNewParamsRecurringCommitProrationRoundingInvoice{
					DecimalPlaces:  -5,
					RoundingMethod: "HALF_UP",
				},
			},
			RateType:            "COMMIT_RATE",
			RecurrenceFrequency: "MONTHLY",
			RolloverFraction:    metronome.Float(0),
			Specifiers: []shared.CommitSpecifierInputParam{{
				PresentationGroupValues: map[string]string{
					"foo": "string",
				},
				PricingGroupValues: map[string]string{
					"foo": "string",
				},
				ProductID:   metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				ProductTags: []string{"string"},
			}},
			SubscriptionConfig: metronome.V1ContractNewParamsRecurringCommitSubscriptionConfig{
				ApplySeatIncreaseConfig: metronome.V1ContractNewParamsRecurringCommitSubscriptionConfigApplySeatIncreaseConfig{
					IsProrated: true,
				},
				SubscriptionID: "subscription_id",
				AccessPolicy:   "BILLING_PERIOD_PAID",
				Allocation:     "INDIVIDUAL",
			},
			TemporaryID: metronome.String("temporary_id"),
		}},
		RecurringCredits: []metronome.V1ContractNewParamsRecurringCredit{{
			AccessAmount: metronome.V1ContractNewParamsRecurringCreditAccessAmount{
				UnitPrice:    0,
				AccessType:   "SPEND",
				CreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				Quantity:     metronome.Float(0),
			},
			CommitDuration: metronome.V1ContractNewParamsRecurringCreditCommitDuration{
				Value: 0,
				Unit:  "PERIODS",
			},
			Priority:              0,
			ProductID:             "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			StartingAt:            time.Now(),
			AnchorDate:            metronome.Time(time.Now()),
			ApplicableProductIDs:  []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
			ApplicableProductTags: []string{"string"},
			CustomFields: map[string]string{
				"foo": "string",
			},
			Description:  metronome.String("description"),
			EndingBefore: metronome.Time(time.Now()),
			HierarchyConfiguration: shared.CommitHierarchyConfigurationParam{
				ChildAccess: shared.CommitHierarchyConfigurationChildAccessUnionParam{
					OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll: &shared.CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam{
						Type: "ALL",
					},
				},
			},
			Name:                 metronome.String("x"),
			NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
			Proration:            "NONE",
			ProrationRounding: metronome.V1ContractNewParamsRecurringCreditProrationRounding{
				Access: metronome.V1ContractNewParamsRecurringCreditProrationRoundingAccess{
					DecimalPlaces:  -5,
					RoundingMethod: "HALF_UP",
				},
			},
			RateType:            "COMMIT_RATE",
			RecurrenceFrequency: "MONTHLY",
			RolloverFraction:    metronome.Float(0),
			Specifiers: []shared.CommitSpecifierInputParam{{
				PresentationGroupValues: map[string]string{
					"foo": "string",
				},
				PricingGroupValues: map[string]string{
					"foo": "string",
				},
				ProductID:   metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				ProductTags: []string{"string"},
			}},
			SubscriptionConfig: metronome.V1ContractNewParamsRecurringCreditSubscriptionConfig{
				ApplySeatIncreaseConfig: metronome.V1ContractNewParamsRecurringCreditSubscriptionConfigApplySeatIncreaseConfig{
					IsProrated: true,
				},
				SubscriptionID: "subscription_id",
				AccessPolicy:   "BILLING_PERIOD_PAID",
				Allocation:     "INDIVIDUAL",
			},
			TemporaryID: metronome.String("temporary_id"),
		}},
		ResellerRoyalties: []metronome.V1ContractNewParamsResellerRoyalty{{
			Fraction:              0,
			NetsuiteResellerID:    "netsuite_reseller_id",
			ResellerType:          "AWS",
			StartingAt:            time.Now(),
			ApplicableProductIDs:  []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
			ApplicableProductTags: []string{"string"},
			AwsOptions: metronome.V1ContractNewParamsResellerRoyaltyAwsOptions{
				AwsAccountNumber:    metronome.String("aws_account_number"),
				AwsOfferID:          metronome.String("aws_offer_id"),
				AwsPayerReferenceID: metronome.String("aws_payer_reference_id"),
			},
			EndingBefore: metronome.Time(time.Now()),
			GcpOptions: metronome.V1ContractNewParamsResellerRoyaltyGcpOptions{
				GcpAccountID: metronome.String("gcp_account_id"),
				GcpOfferID:   metronome.String("gcp_offer_id"),
			},
			ResellerContractValue: metronome.Float(0),
		}},
		RevenueSystemConfiguration: metronome.V1ContractNewParamsRevenueSystemConfiguration{
			DeliveryMethod:               "direct_to_billing_provider",
			Provider:                     "netsuite",
			RevenueSystemConfigurationID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
		},
		SalesforceOpportunityID: metronome.String("salesforce_opportunity_id"),
		ScheduledCharges: []metronome.V1ContractNewParamsScheduledCharge{{
			ProductID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			Schedule: metronome.V1ContractNewParamsScheduledChargeSchedule{
				CreditTypeID:                 metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				DoNotInvoice:                 metronome.Bool(true),
				QuantityToFiatConversionRate: metronome.Float(0),
				RecurringSchedule: metronome.V1ContractNewParamsScheduledChargeScheduleRecurringSchedule{
					AmountDistribution: "DIVIDED",
					EndingBefore:       time.Now(),
					Frequency:          "MONTHLY",
					StartingAt:         time.Now(),
					Amount:             metronome.Float(0),
					Quantity:           metronome.Float(0),
					UnitPrice:          metronome.Float(0),
				},
				ScheduleItems: []metronome.V1ContractNewParamsScheduledChargeScheduleScheduleItem{{
					Timestamp: time.Now(),
					Amount:    metronome.Float(0),
					Quantity:  metronome.Float(0),
					UnitPrice: metronome.Float(0),
				}},
			},
			CustomFields: map[string]string{
				"foo": "string",
			},
			Name:                 metronome.String("x"),
			NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
		}},
		ScheduledChargesOnUsageInvoices: metronome.V1ContractNewParamsScheduledChargesOnUsageInvoicesAll,
		SpendThresholdConfiguration: shared.SpendThresholdConfigurationParam{
			Commit: shared.BaseThresholdCommitParam{
				ProductID:   "product_id",
				Description: metronome.String("description"),
				Name:        metronome.String("name"),
				Priority:    metronome.Float(0),
			},
			IsEnabled: true,
			PaymentGateConfig: shared.PaymentGateConfigParam{
				PaymentGateType: shared.PaymentGateConfigPaymentGateTypeNone,
				PrecalculatedTaxConfig: shared.PaymentGateConfigPrecalculatedTaxConfigParam{
					TaxAmount: 0,
					TaxName:   metronome.String("tax_name"),
				},
				StripeConfig: shared.PaymentGateConfigStripeConfigParam{
					PaymentType: "INVOICE",
					InvoiceMetadata: map[string]string{
						"foo": "string",
					},
				},
				TaxType: shared.PaymentGateConfigTaxTypeNone,
			},
			ThresholdAmount: 0,
			DiscountConfiguration: shared.SpendThresholdConfigurationDiscountConfigurationParam{
				PaymentFraction: 0,
				Cap: shared.SpendThresholdConfigurationDiscountConfigurationCapParam{
					Amount:            0,
					SpendTrackerAlias: "spend_tracker_alias",
				},
			},
		},
		SpendTrackers: []metronome.V1ContractNewParamsSpendTracker{{
			Alias: "alias",
			ApplicableSpendSpecifiers: []metronome.V1ContractNewParamsSpendTrackerApplicableSpendSpecifier{{
				Sources:    []string{"THRESHOLD_RECHARGE"},
				SpendType:  "COMMIT_PURCHASE",
				Discounted: "ANY",
			}},
			CreditTypeID:   "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			ResetFrequency: "BILLING_PERIOD",
		}},
		Subscriptions: []metronome.V1ContractNewParamsSubscription{{
			CollectionSchedule: "ADVANCE",
			Proration: metronome.V1ContractNewParamsSubscriptionProration{
				InvoiceBehavior: "BILL_IMMEDIATELY",
				IsProrated:      metronome.Bool(true),
				Rounding: metronome.V1ContractNewParamsSubscriptionProrationRounding{
					DecimalPlaces:  -5,
					RoundingMethod: "HALF_UP",
				},
			},
			SubscriptionRate: metronome.V1ContractNewParamsSubscriptionSubscriptionRate{
				BillingFrequency: "MONTHLY",
				ProductID:        "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			},
			BillingCycleConfig: metronome.V1ContractNewParamsSubscriptionBillingCycleConfig{
				AnchorDate:       metronome.Time(time.Now()),
				InvoicePlacement: "ON_SCHEDULED_INVOICE",
			},
			CustomFields: map[string]string{
				"foo": "string",
			},
			Description:     metronome.String("description"),
			EndingBefore:    metronome.Time(time.Now()),
			InitialQuantity: metronome.Float(0),
			Name:            metronome.String("name"),
			PaymentGateConfig: metronome.V1ContractNewParamsSubscriptionPaymentGateConfig{
				PaymentGateType: "STRIPE",
				TaxType:         "NONE",
			},
			QuantityManagementMode: "SEAT_BASED",
			SeatConfig: metronome.V1ContractNewParamsSubscriptionSeatConfig{
				InitialSeatIDs:         []string{"string"},
				SeatGroupKey:           "seat_group_key",
				InitialUnassignedSeats: metronome.Float(0),
			},
			StartingAt:  metronome.Time(time.Now()),
			TemporaryID: metronome.String("temporary_id"),
		}},
		TotalContractValue: metronome.Float(0),
		Transition: metronome.V1ContractNewParamsTransition{
			FromContractID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			Type:           "RENEWAL",
			FutureInvoiceBehavior: metronome.V1ContractNewParamsTransitionFutureInvoiceBehavior{
				Trueup: "REMOVE",
			},
		},
		UniquenessKey: metronome.String("x"),
		UsageFilter: shared.BaseUsageFilterParam{
			GroupKey:    "group_key",
			GroupValues: []string{"string"},
			StartingAt:  metronome.Time(time.Now()),
		},
		UsageStatementSchedule: metronome.V1ContractNewParamsUsageStatementSchedule{
			Frequency:                   "MONTHLY",
			BillingAnchorDate:           metronome.Time(time.Now()),
			Day:                         "FIRST_OF_MONTH",
			InvoiceGenerationStartingAt: metronome.Time(time.Now()),
		},
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractGetWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.Get(context.TODO(), metronome.V1ContractGetParams{
		ContractID:     "d7abd0cd-4ae9-4db7-8676-e986a4ebd8dc",
		CustomerID:     "13117714-3f05-48e5-a6e9-a66093f13b4d",
		IncludeBalance: metronome.Bool(true),
		IncludeLedgers: metronome.Bool(true),
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractListWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.List(context.TODO(), metronome.V1ContractListParams{
		CustomerID:      "9b85c1c1-5238-4f2a-a409-61412905e1e1",
		CoveringDate:    metronome.Time(time.Now()),
		Cursor:          metronome.String("cursor"),
		IncludeArchived: metronome.Bool(true),
		IncludeBalance:  metronome.Bool(true),
		IncludeLedgers:  metronome.Bool(true),
		Limit:           metronome.Int(1),
		StartingAt:      metronome.Time(time.Now()),
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractAddManualBalanceEntryWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	err := client.V1.Contracts.AddManualBalanceEntry(context.TODO(), metronome.V1ContractAddManualBalanceEntryParams{
		ID:         "6162d87b-e5db-4a33-b7f2-76ce6ead4e85",
		Amount:     -1000,
		CustomerID: "13117714-3f05-48e5-a6e9-a66093f13b4d",
		Reason:     "Reason for entry",
		SegmentID:  "66368e29-3f97-4d15-a6e9-120897f0070a",
		ContractID: metronome.String("d7abd0cd-4ae9-4db7-8676-e986a4ebd8dc"),
		PerGroupAmounts: map[string]float64{
			"foo": 0,
		},
		Timestamp:     metronome.Time(time.Now()),
		UniquenessKey: metronome.String("x"),
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractAmendWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.Amend(context.TODO(), metronome.V1ContractAmendParams{
		ContractID: "d7abd0cd-4ae9-4db7-8676-e986a4ebd8dc",
		CustomerID: "13117714-3f05-48e5-a6e9-a66093f13b4d",
		StartingAt: time.Now(),
		Commits: []metronome.V1ContractAmendParamsCommit{{
			ProductID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			Type:      "PREPAID",
			AccessSchedule: metronome.V1ContractAmendParamsCommitAccessSchedule{
				ScheduleItems: []metronome.V1ContractAmendParamsCommitAccessScheduleScheduleItem{{
					Amount:       0,
					EndingBefore: time.Now(),
					StartingAt:   time.Now(),
				}},
				AccessType:   "SPEND",
				CreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			},
			Amount:                metronome.Float(0),
			ApplicableProductIDs:  []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
			ApplicableProductTags: []string{"string"},
			CustomFields: map[string]string{
				"foo": "string",
			},
			Description: metronome.String("description"),
			HierarchyConfiguration: shared.CommitHierarchyConfigurationParam{
				ChildAccess: shared.CommitHierarchyConfigurationChildAccessUnionParam{
					OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll: &shared.CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam{
						Type: "ALL",
					},
				},
			},
			InvoiceSchedule: metronome.V1ContractAmendParamsCommitInvoiceSchedule{
				CreditTypeID:                 metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				DoNotInvoice:                 metronome.Bool(true),
				QuantityToFiatConversionRate: metronome.Float(0),
				RecurringSchedule: metronome.V1ContractAmendParamsCommitInvoiceScheduleRecurringSchedule{
					AmountDistribution: "DIVIDED",
					EndingBefore:       time.Now(),
					Frequency:          "MONTHLY",
					StartingAt:         time.Now(),
					Amount:             metronome.Float(0),
					Quantity:           metronome.Float(0),
					UnitPrice:          metronome.Float(0),
				},
				ScheduleItems: []metronome.V1ContractAmendParamsCommitInvoiceScheduleScheduleItem{{
					Timestamp: time.Now(),
					Amount:    metronome.Float(0),
					Quantity:  metronome.Float(0),
					UnitPrice: metronome.Float(0),
				}},
			},
			Name:                 metronome.String("x"),
			NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
			Priority:             metronome.Float(0),
			RateType:             "COMMIT_RATE",
			RolloverFraction:     metronome.Float(0),
			Specifiers: []shared.CommitSpecifierInputParam{{
				PresentationGroupValues: map[string]string{
					"foo": "string",
				},
				PricingGroupValues: map[string]string{
					"foo": "string",
				},
				ProductID:   metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				ProductTags: []string{"string"},
			}},
			SpendTrackerAttributes: metronome.V1ContractAmendParamsCommitSpendTrackerAttributes{
				CountsAsDiscounted: true,
			},
			TemporaryID: metronome.String("temporary_id"),
		}},
		Credits: []metronome.V1ContractAmendParamsCredit{{
			AccessSchedule: metronome.V1ContractAmendParamsCreditAccessSchedule{
				ScheduleItems: []metronome.V1ContractAmendParamsCreditAccessScheduleScheduleItem{{
					Amount:       0,
					EndingBefore: time.Now(),
					StartingAt:   time.Now(),
				}},
				AccessType:   "SPEND",
				CreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			},
			ProductID:             "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			ApplicableProductIDs:  []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
			ApplicableProductTags: []string{"string"},
			CustomFields: map[string]string{
				"foo": "string",
			},
			Description: metronome.String("description"),
			HierarchyConfiguration: shared.CommitHierarchyConfigurationParam{
				ChildAccess: shared.CommitHierarchyConfigurationChildAccessUnionParam{
					OfCommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAll: &shared.CommitHierarchyConfigurationChildAccessCommitHierarchyChildAccessAllParam{
						Type: "ALL",
					},
				},
			},
			Name:                 metronome.String("x"),
			NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
			Priority:             metronome.Float(0),
			RateType:             "COMMIT_RATE",
			RolloverFraction:     metronome.Float(0),
			Specifiers: []shared.CommitSpecifierInputParam{{
				PresentationGroupValues: map[string]string{
					"foo": "string",
				},
				PricingGroupValues: map[string]string{
					"foo": "string",
				},
				ProductID:   metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				ProductTags: []string{"string"},
			}},
		}},
		CustomFields: map[string]string{
			"foo": "string",
		},
		Discounts: []metronome.V1ContractAmendParamsDiscount{{
			ProductID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			Schedule: metronome.V1ContractAmendParamsDiscountSchedule{
				CreditTypeID:                 metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				DoNotInvoice:                 metronome.Bool(true),
				QuantityToFiatConversionRate: metronome.Float(0),
				RecurringSchedule: metronome.V1ContractAmendParamsDiscountScheduleRecurringSchedule{
					AmountDistribution: "DIVIDED",
					EndingBefore:       time.Now(),
					Frequency:          "MONTHLY",
					StartingAt:         time.Now(),
					Amount:             metronome.Float(0),
					Quantity:           metronome.Float(0),
					UnitPrice:          metronome.Float(0),
				},
				ScheduleItems: []metronome.V1ContractAmendParamsDiscountScheduleScheduleItem{{
					Timestamp: time.Now(),
					Amount:    metronome.Float(0),
					Quantity:  metronome.Float(0),
					UnitPrice: metronome.Float(0),
				}},
			},
			CustomFields: map[string]string{
				"foo": "string",
			},
			Name:                 metronome.String("x"),
			NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
		}},
		NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
		ContractOverrides: []metronome.V1ContractAmendParamsOverride{{
			StartingAt:            time.Now(),
			ApplicableProductTags: []string{"string"},
			EndingBefore:          metronome.Time(time.Now()),
			Entitled:              metronome.Bool(true),
			IsCommitSpecific:      metronome.Bool(true),
			Multiplier:            metronome.Float(0),
			OverrideSpecifiers: []metronome.V1ContractAmendParamsOverrideOverrideSpecifier{{
				AnyCommitOrCreditIDs: []string{"string"},
				BillingFrequency:     "MONTHLY",
				CommitIDs:            []string{"string"},
				PresentationGroupValues: map[string]string{
					"foo": "string",
				},
				PricingGroupValues: map[string]string{
					"foo": "string",
				},
				ProductID:          metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				ProductTags:        []string{"string"},
				RecurringCommitIDs: []string{"string"},
			}},
			OverwriteRate: metronome.V1ContractAmendParamsOverrideOverwriteRate{
				RateType:     "FLAT",
				CreditTypeID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				CustomRate: map[string]any{
					"foo": "bar",
				},
				IsProrated: metronome.Bool(true),
				Price:      metronome.Float(0),
				Quantity:   metronome.Float(0),
				Tiers: []shared.TierParam{{
					Price: 0,
					Size:  metronome.Float(0),
				}},
			},
			Priority:  metronome.Float(0),
			ProductID: metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			Target:    "COMMIT_RATE",
			Tiers: []metronome.V1ContractAmendParamsOverrideTier{{
				Multiplier: 0,
				Size:       metronome.Float(0),
			}},
			Type: "OVERWRITE",
		}},
		ProfessionalServices: []metronome.V1ContractAmendParamsProfessionalService{{
			MaxAmount: 0,
			ProductID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			Quantity:  0,
			UnitPrice: 0,
			CustomFields: map[string]string{
				"foo": "string",
			},
			Description:          metronome.String("description"),
			NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
		}},
		ResellerRoyalties: []metronome.V1ContractAmendParamsResellerRoyalty{{
			ResellerType:          "AWS",
			ApplicableProductIDs:  []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
			ApplicableProductTags: []string{"string"},
			AwsOptions: metronome.V1ContractAmendParamsResellerRoyaltyAwsOptions{
				AwsAccountNumber:    metronome.String("aws_account_number"),
				AwsOfferID:          metronome.String("aws_offer_id"),
				AwsPayerReferenceID: metronome.String("aws_payer_reference_id"),
			},
			EndingBefore: metronome.Time(time.Now()),
			Fraction:     metronome.Float(0),
			GcpOptions: metronome.V1ContractAmendParamsResellerRoyaltyGcpOptions{
				GcpAccountID: metronome.String("gcp_account_id"),
				GcpOfferID:   metronome.String("gcp_offer_id"),
			},
			NetsuiteResellerID:    metronome.String("netsuite_reseller_id"),
			ResellerContractValue: metronome.Float(0),
			StartingAt:            metronome.Time(time.Now()),
		}},
		SalesforceOpportunityID: metronome.String("salesforce_opportunity_id"),
		ScheduledCharges: []metronome.V1ContractAmendParamsScheduledCharge{{
			ProductID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			Schedule: metronome.V1ContractAmendParamsScheduledChargeSchedule{
				CreditTypeID:                 metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				DoNotInvoice:                 metronome.Bool(true),
				QuantityToFiatConversionRate: metronome.Float(0),
				RecurringSchedule: metronome.V1ContractAmendParamsScheduledChargeScheduleRecurringSchedule{
					AmountDistribution: "DIVIDED",
					EndingBefore:       time.Now(),
					Frequency:          "MONTHLY",
					StartingAt:         time.Now(),
					Amount:             metronome.Float(0),
					Quantity:           metronome.Float(0),
					UnitPrice:          metronome.Float(0),
				},
				ScheduleItems: []metronome.V1ContractAmendParamsScheduledChargeScheduleScheduleItem{{
					Timestamp: time.Now(),
					Amount:    metronome.Float(0),
					Quantity:  metronome.Float(0),
					UnitPrice: metronome.Float(0),
				}},
			},
			CustomFields: map[string]string{
				"foo": "string",
			},
			Name:                 metronome.String("x"),
			NetsuiteSalesOrderID: metronome.String("netsuite_sales_order_id"),
		}},
		TotalContractValue: metronome.Float(0),
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractArchive(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.Archive(context.TODO(), metronome.V1ContractArchiveParams{
		ContractID:   "d7abd0cd-4ae9-4db7-8676-e986a4ebd8dc",
		CustomerID:   "13117714-3f05-48e5-a6e9-a66093f13b4d",
		VoidInvoices: true,
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractNewHistoricalInvoices(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.NewHistoricalInvoices(context.TODO(), metronome.V1ContractNewHistoricalInvoicesParams{
		Invoices: []metronome.V1ContractNewHistoricalInvoicesParamsInvoice{{
			ContractID:         "d7abd0cd-4ae9-4db7-8676-e986a4ebd8dc",
			CreditTypeID:       "2714e483-4ff1-48e4-9e25-ac732e8f24f2",
			CustomerID:         "13117714-3f05-48e5-a6e9-a66093f13b4d",
			ExclusiveEndDate:   time.Now(),
			InclusiveStartDate: time.Now(),
			IssueDate:          time.Now(),
			UsageLineItems: []metronome.V1ContractNewHistoricalInvoicesParamsInvoiceUsageLineItem{{
				ExclusiveEndDate:   time.Now(),
				InclusiveStartDate: time.Now(),
				ProductID:          "f14d6729-6a44-4b13-9908-9387f1918790",
				PresentationGroupValues: map[string]string{
					"foo": "string",
				},
				PricingGroupValues: map[string]string{
					"foo": "string",
				},
				Quantity: metronome.Float(100),
				SubtotalsWithQuantity: []metronome.V1ContractNewHistoricalInvoicesParamsInvoiceUsageLineItemSubtotalsWithQuantity{{
					ExclusiveEndDate:   time.Now(),
					InclusiveStartDate: time.Now(),
					Quantity:           0,
				}},
			}},
			BillableStatus:       "billable",
			BreakdownGranularity: "HOUR",
			CustomFields: map[string]string{
				"foo": "string",
			},
		}},
		Preview: false,
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractGetNetBalanceWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.GetNetBalance(context.TODO(), metronome.V1ContractGetNetBalanceParams{
		CustomerID:   "13117714-3f05-48e5-a6e9-a66093f13b4d",
		AccessType:   metronome.V1ContractGetNetBalanceParamsAccessTypeSpend,
		CreditTypeID: metronome.String("2714e483-4ff1-48e4-9e25-ac732e8f24f2"),
		Filters: []shared.BalanceFilterParam{{
			BalanceTypes: []string{"CREDIT"},
			CustomFields: map[string]string{
				"campaign": "free-trial",
			},
			IDs: []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
		}, {
			BalanceTypes: []string{"PREPAID_COMMIT", "POSTPAID_COMMIT"},
			CustomFields: map[string]string{
				"campaign": "signup-promotion",
			},
			IDs: []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
		}},
		InvoiceInclusionMode: metronome.V1ContractGetNetBalanceParamsInvoiceInclusionModeFinalized,
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractGetSubscriptionSeatsHistoryWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.GetSubscriptionSeatsHistory(context.TODO(), metronome.V1ContractGetSubscriptionSeatsHistoryParams{
		ContractID:     "d7abd0cd-4ae9-4db7-8676-e986a4ebd8dc",
		CustomerID:     "13117714-3f05-48e5-a6e9-a66093f13b4d",
		SubscriptionID: "1a824d53-bde6-4d82-96d7-6347ff227d5c",
		CoveringDate:   metronome.Time(time.Now()),
		Cursor:         metronome.String("cursor"),
		EndingBefore:   metronome.Time(time.Now()),
		Limit:          metronome.Int(10),
		StartingAt:     metronome.Time(time.Now()),
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractGetSubscriptionStatus(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.GetSubscriptionStatus(context.TODO(), metronome.V1ContractGetSubscriptionStatusParams{
		ContractID:     "da4fe8ae-3f52-4bca-aadb-1ac21fbaaa2a",
		CustomerID:     "0353d10f-9f86-4efb-aeb2-8f207bdfdb4c",
		SubscriptionID: "2c92a8fa-8c44-4f24-a583-43c447735f62",
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractListBalancesWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.ListBalances(context.TODO(), metronome.V1ContractListBalancesParams{
		CustomerID:              "13117714-3f05-48e5-a6e9-a66093f13b4d",
		ID:                      metronome.String("6162d87b-e5db-4a33-b7f2-76ce6ead4e85"),
		AccessType:              metronome.V1ContractListBalancesParamsAccessTypeSpend,
		CoveringDate:            metronome.Time(time.Now()),
		EffectiveBefore:         metronome.Time(time.Now()),
		ExcludeZeroBalances:     metronome.Bool(true),
		IncludeArchived:         metronome.Bool(true),
		IncludeBalance:          metronome.Bool(true),
		IncludeContractBalances: metronome.Bool(true),
		IncludeLedgers:          metronome.Bool(true),
		Limit:                   metronome.Int(1),
		NextPage:                metronome.String("next_page"),
		StartingAt:              metronome.Time(time.Now()),
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractListSeatBalancesWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.ListSeatBalances(context.TODO(), metronome.V1ContractListSeatBalancesParams{
		ContractID:               "d7abd0cd-4ae9-4db7-8676-e986a4ebd8dc",
		CustomerID:               "13117714-3f05-48e5-a6e9-a66093f13b4d",
		CoveringDate:             metronome.Time(time.Now()),
		Cursor:                   metronome.String("cursor"),
		EffectiveBefore:          metronome.Time(time.Now()),
		IncludeCreditsAndCommits: metronome.Bool(true),
		IncludeLedgers:           metronome.Bool(true),
		Limit:                    metronome.Int(25),
		SeatIDs:                  []string{"string"},
		SkipMissingSeatIDs:       metronome.Bool(true),
		StartingAt:               metronome.Time(time.Now()),
		SubscriptionIDs:          []string{"8deed800-1b7a-495d-a207-6c52bac54dc9"},
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractGetRateScheduleWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.GetRateSchedule(context.TODO(), metronome.V1ContractGetRateScheduleParams{
		ContractID: "d7abd0cd-4ae9-4db7-8676-e986a4ebd8dc",
		CustomerID: "13117714-3f05-48e5-a6e9-a66093f13b4d",
		Limit:      metronome.Int(1),
		NextPage:   metronome.String("next_page"),
		At:         metronome.Time(time.Now()),
		Selectors: []metronome.V1ContractGetRateScheduleParamsSelector{{
			BillingFrequency: "MONTHLY",
			PartialPricingGroupValues: map[string]string{
				"region": "us-west-2",
				"cloud":  "aws",
			},
			PricingGroupValues: map[string]string{
				"foo": "string",
			},
			ProductID:   metronome.String("d6300dbb-882e-4d2d-8dec-5125d16b65d0"),
			ProductTags: []string{"string"},
		}},
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractGetSubscriptionQuantityHistory(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.GetSubscriptionQuantityHistory(context.TODO(), metronome.V1ContractGetSubscriptionQuantityHistoryParams{
		ContractID:     "d7abd0cd-4ae9-4db7-8676-e986a4ebd8dc",
		CustomerID:     "13117714-3f05-48e5-a6e9-a66093f13b4d",
		SubscriptionID: "1a824d53-bde6-4d82-96d7-6347ff227d5c",
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractScheduleProServicesInvoiceWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.ScheduleProServicesInvoice(context.TODO(), metronome.V1ContractScheduleProServicesInvoiceParams{
		ContractID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		CustomerID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		IssuedAt:   time.Now(),
		LineItems: []metronome.V1ContractScheduleProServicesInvoiceParamsLineItem{{
			ProfessionalServiceID:       "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			AmendmentID:                 metronome.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			Amount:                      metronome.Float(0),
			Metadata:                    metronome.String("metadata"),
			NetsuiteInvoiceBillingEnd:   metronome.Time(time.Now()),
			NetsuiteInvoiceBillingStart: metronome.Time(time.Now()),
			Quantity:                    metronome.Float(0),
			UnitPrice:                   metronome.Float(0),
		}},
		NetsuiteInvoiceHeaderEnd:   metronome.Time(time.Now()),
		NetsuiteInvoiceHeaderStart: metronome.Time(time.Now()),
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractSetUsageFilter(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	err := client.V1.Contracts.SetUsageFilter(context.TODO(), metronome.V1ContractSetUsageFilterParams{
		ContractID:  "d7abd0cd-4ae9-4db7-8676-e986a4ebd8dc",
		CustomerID:  "13117714-3f05-48e5-a6e9-a66093f13b4d",
		GroupKey:    "business_subscription_id",
		GroupValues: []string{"ID-1", "ID-2"},
		StartingAt:  time.Now(),
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1ContractUpdateEndDateWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := metronome.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.V1.Contracts.UpdateEndDate(context.TODO(), metronome.V1ContractUpdateEndDateParams{
		ContractID:                        "d7abd0cd-4ae9-4db7-8676-e986a4ebd8dc",
		CustomerID:                        "13117714-3f05-48e5-a6e9-a66093f13b4d",
		AllowEndingBeforeFinalizedInvoice: metronome.Bool(true),
		AllowSubhourAlignment:             metronome.Bool(true),
		EndingBefore:                      metronome.Time(time.Now()),
	})
	if err != nil {
		var apierr *metronome.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
