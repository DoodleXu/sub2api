// Package upstreamcost contains the transport-independent upstream accounting contract.
package upstreamcost

import (
	"github.com/shopspring/decimal"
	"time"
)

type Settings struct {
	Enabled         bool `json:"enabled"`
	IntervalMinutes int  `json:"interval_minutes"`
	Shadow          bool `json:"shadow"`
}

func DefaultSettings() Settings { return Settings{Enabled: true, IntervalMinutes: 5, Shadow: true} }

type Config struct {
	Enabled        bool             `json:"enabled"`
	ExternalShared bool             `json:"external_shared"`
	Timezone       string           `json:"timezone"`
	QuotaPerUnit   *decimal.Decimal `json:"quota_per_unit"`
}

func DefaultConfig() Config { return Config{Enabled: true, Timezone: "Asia/Shanghai"} }

type Observation struct {
	DailySupported bool                       `json:"daily_supported"`
	At             time.Time                  `json:"at"`
	Adapter        string                     `json:"adapter"`
	Timezone       string                     `json:"timezone"`
	TimezoneBasis  string                     `json:"timezone_basis"`
	Today          *decimal.Decimal           `json:"today"`
	Total          *decimal.Decimal           `json:"total"`
	Daily          map[string]decimal.Decimal `json:"daily,omitempty"`
	RawQuota       *decimal.Decimal           `json:"raw_quota,omitempty"`
	QuotaPerUnit   *decimal.Decimal           `json:"quota_per_unit,omitempty"`
	UnitBasis      string                     `json:"unit_basis"`
	Requests       *int64                     `json:"requests,omitempty"`
}

type Period struct {
	Start    time.Time        `json:"start"`
	End      time.Time        `json:"end"`
	Cost     *decimal.Decimal `json:"cost"`
	Income   decimal.Decimal  `json:"income"`
	Status   string           `json:"status"`
	Basis    string           `json:"basis"`
	Revision int64            `json:"revision"`
}

type Source struct {
	RetryNotBefore      *time.Time   `json:"retry_not_before"`
	HasActiveBindings   bool         `json:"has_active_bindings"`
	ExpectedCredentials []byte       `json:"-"`
	ID                  int64        `json:"id"`
	Fingerprint         string       `json:"-"`
	Origin              string       `json:"origin"`
	AccountID           int64        `json:"-"`
	AccountIDs          []int64      `json:"account_ids"`
	Config              Config       `json:"config"`
	Previous            *Observation `json:"observation"`
	Baseline            *Observation `json:"baseline"`
	TrackingStartedAt   *time.Time   `json:"tracking_started_at"`
	Status              string       `json:"status"`
	LastError           string       `json:"last_error,omitempty"`
	NextAt              time.Time    `json:"next_at"`
	FreshUntil          *time.Time   `json:"fresh_until"`
	FailureCount        int          `json:"failure_count"`
	Lease               string       `json:"-"`
	Revision            int64        `json:"revision"`
}

type Accounting struct {
	Start             time.Time        `json:"start"`
	End               time.Time        `json:"end"`
	TrackingStartedAt *time.Time       `json:"tracking_started_at"`
	AsOf              *time.Time       `json:"as_of"`
	Status            string           `json:"status"`
	Income            *decimal.Decimal `json:"income"`
	Cost              *decimal.Decimal `json:"cost"`
	Profit            *decimal.Decimal `json:"profit"`
	ProfitRate        *decimal.Decimal `json:"profit_rate"`
	ObservedCost      *decimal.Decimal `json:"observed_cost"`
	EstimatedCost     decimal.Decimal  `json:"estimated_cost"`
	PendingIncome     decimal.Decimal  `json:"pending_income"`
	CoveredSources    int              `json:"covered_sources"`
	TotalSources      int              `json:"total_sources"`
	Shared            bool             `json:"shared"`
	ExternalShared    bool             `json:"external_shared"`
	Revision          int64            `json:"revision"`
	Reasons           []string         `json:"reasons"`
}

type Summary struct {
	Enabled bool        `json:"enabled"`
	Today   *Accounting `json:"today"`
	Total   *Accounting `json:"total"`
	Shadow  bool        `json:"shadow"`
}

func Money(d decimal.Decimal) *decimal.Decimal { return &d }
