package model

import (
	"fmt"
	"strings"
	"time"
)

// CrawlResult wraps the full output of a crawl run, suitable for JSON checkpointing and Excel export.
type CrawlResult struct {
	CrawledAt      time.Time `json:"crawled_at"`
	TargetURL      string    `json:"target_url"`
	Query          string    `json:"query"`
	TotalAvailable int       `json:"total_available"`
	RequestedLimit int       `json:"requested_limit"`
	Products       []Product `json:"products"`
}

// Product holds all designated product detail information required by the assessment.
type Product struct {
	ProductID           string               `json:"product_id"`
	ModelNumber         string               `json:"model_number"`
	URL                 string               `json:"url"`
	Breadcrumb          string               `json:"breadcrumb"`
	BreadcrumbItems     []string             `json:"breadcrumb_items"`
	Category            string               `json:"category"`
	Brand               string               `json:"brand"`
	Sport               []string             `json:"sport,omitempty"`
	ProductType         []string             `json:"product_type,omitempty"`
	Name                string               `json:"name"`
	Color               string               `json:"color,omitempty"`
	StandardPrice       float64              `json:"standard_price"`
	SalePrice           float64              `json:"sale_price"`
	CurrentPrice        float64              `json:"current_price"`
	DiscountText        string               `json:"discount_text,omitempty"`
	PriceDisplay        string               `json:"price_display"`
	ImageURLs           []string             `json:"image_urls"`
	AvailableSizes      []string             `json:"available_sizes"`
	AllSizes            []string             `json:"all_sizes"`
	SenseOfSize         string               `json:"sense_of_size"`
	ProductFit          []string             `json:"product_fit,omitempty"`
	CoordinatedProducts []CoordinatedProduct `json:"coordinated_products,omitempty"`
	DescriptionTitle    string               `json:"description_title"`
	GeneralDescription  string               `json:"general_description"`
	DescriptionItems    []string             `json:"description_items,omitempty"`
	SizeChartID         string               `json:"size_chart_id,omitempty"`
	SizeTable           *SizeTable           `json:"size_table,omitempty"`
	SpecialFunctions    []SpecialFunction    `json:"special_functions,omitempty"`
	ReviewSummary       ReviewSummary        `json:"review_summary"`
	Reviews             []Review             `json:"reviews,omitempty"`
	Keywords            []string             `json:"keywords,omitempty"`
	KeywordsCSV         string               `json:"keywords_csv"`
}

// SizeTable stores a product's size chart while preserving both size sequence and measurement order.
type SizeTable struct {
	ChartType        string    `json:"chart_type"`
	Title            string    `json:"title"`
	MeasurementNames []string  `json:"measurement_names"`
	Rows             []SizeRow `json:"rows"`
}

// FormatSequenceSummary returns a compact, ordered summary of all sizes and their measurements.
func (st *SizeTable) FormatSequenceSummary() string {
	if st == nil || len(st.Rows) == 0 {
		return ""
	}
	parts := make([]string, 0, len(st.Rows))
	for _, row := range st.Rows {
		mParts := make([]string, 0, len(row.Measurements))
		for _, m := range row.Measurements {
			if m.Value != "" {
				mParts = append(mParts, fmt.Sprintf("%s=%s", m.Name, m.Value))
			}
		}
		if len(mParts) > 0 {
			parts = append(parts, fmt.Sprintf("%s: %s", row.Size, strings.Join(mParts, ", ")))
		}
	}
	return strings.Join(parts, " | ")
}

// SizeRow represents a single size (e.g., J/XS, J/S, J/M) in exact chart order.
type SizeRow struct {
	Sequence     int               `json:"sequence"`
	Size         string            `json:"size"`
	Measurements []SizeMeasurement `json:"measurements"`
}

// MeasurementMap returns a quick lookup of measurement name -> value.
func (r SizeRow) MeasurementMap() map[string]string {
	m := make(map[string]string, len(r.Measurements))
	for _, item := range r.Measurements {
		m[item.Name] = item.Value
	}
	return m
}

// FormatOrdered returns all measurements for this size as an ordered string.
func (r SizeRow) FormatOrdered() string {
	parts := make([]string, 0, len(r.Measurements))
	for _, item := range r.Measurements {
		parts = append(parts, fmt.Sprintf("%s: %s", item.Name, item.Value))
	}
	return strings.Join(parts, " / ")
}

// SizeMeasurement represents one measurement attribute (e.g., 胸囲: 108cm).
type SizeMeasurement struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// CoordinatedProduct represents an item from "Let's complete the coordination" (Complete the Look).
type CoordinatedProduct struct {
	Sequence      int     `json:"sequence"`
	ProductID     string  `json:"product_id"`
	ModelNumber   string  `json:"model_number,omitempty"`
	Name          string  `json:"name"`
	OriginalPrice float64 `json:"original_price"`
	SalePrice     float64 `json:"sale_price,omitempty"`
	PriceDisplay  string  `json:"price_display"`
	ImageURL      string  `json:"image_url"`
	ProductURL    string  `json:"product_url"`
}

// SpecialFunction captures technology / special function name and description.
type SpecialFunction struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Source      string `json:"source"`
}

// ReviewSummary captures overall ratings, review count, recommendation rate, and item sub-ratings.
type ReviewSummary struct {
	OverallRating   float64     `json:"overall_rating"`
	ReviewCount     int         `json:"review_count"`
	RecommendedRate float64     `json:"recommended_rate"`
	SubRatings      []SubRating `json:"sub_ratings,omitempty"`
	FitRating       string      `json:"fit_rating,omitempty"`
	LengthRating    string      `json:"length_rating,omitempty"`
	QualityRating   string      `json:"quality_rating,omitempty"`
	ComfortRating   string      `json:"comfort_rating,omitempty"`
}

// SubRating captures a single secondary rating dimension (Fit, Length, Quality, Comfort).
type SubRating struct {
	Key           string  `json:"key"`
	Label         string  `json:"label"`
	AverageRating float64 `json:"average_rating"`
	ValueRange    float64 `json:"value_range"`
	MinLabel      string  `json:"min_label,omitempty"`
	MaxLabel      string  `json:"max_label,omitempty"`
}

// Review captures each individual user review.
type Review struct {
	Sequence       int    `json:"sequence"`
	ReviewID       string `json:"review_id"`
	Date           string `json:"date"`
	SubmissionTime string `json:"submission_time,omitempty"`
	Rating         int    `json:"rating"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	ReviewerID     string `json:"reviewer_id"`
	IsRecommended  bool   `json:"is_recommended"`
}
