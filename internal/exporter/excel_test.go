package exporter

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/sojib/adidas-crawler/internal/model"
	"github.com/xuri/excelize/v2"
)

func TestExportExcel_CreatesAllSheetsAndPreservesSequence(t *testing.T) {
	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "test_output.xlsx")

	res := &model.CrawlResult{
		CrawledAt:      time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC),
		TargetURL:      "https://www.adidas.jp/メンズ-ウェア・服",
		Query:          "メンズ-ウェア・服",
		TotalAvailable: 2235,
		RequestedLimit: 1,
		Products: []model.Product{
			{
				ProductID:          "HR3483",
				ModelNumber:        "BXB27",
				URL:                "https://www.adidas.jp/fur-track-jacket/HR3483.html",
				Breadcrumb:         "トップ / オリジナルス / ウェア・服",
				Category:           "オリジナルス / ウェア・服 / アウター",
				Name:               "ファートラックジャケット",
				StandardPrice:      22000,
				SalePrice:          15400,
				CurrentPrice:       15400,
				PriceDisplay:       "¥15,400 (税込) [定価 ¥22,000 / -30%]",
				ImageURLs:          []string{"https://assets.adidas.com/1.jpg"},
				AvailableSizes:     []string{"J/S", "J/M"},
				AllSizes:           []string{"J/XS", "J/S", "J/M"},
				SenseOfSize:        "3.35/5 (やや大きめ) | レギュラーフィット",
				DescriptionTitle:   "存在感のあるフェイクファージャケット。",
				GeneralDescription: "説明テキスト",
				DescriptionItems:   []string{"フルジップ", "サイドポケット"},
				SizeTable: &model.SizeTable{
					ChartType:        "実寸サイズ",
					Title:            "実寸サイズ",
					MeasurementNames: []string{"胸囲", "うしろ着丈"},
					Rows: []model.SizeRow{
						{
							Sequence: 1,
							Size:     "J/XS",
							Measurements: []model.SizeMeasurement{
								{Name: "胸囲", Value: "108cm"},
								{Name: "うしろ着丈", Value: "62cm"},
							},
						},
						{
							Sequence: 2,
							Size:     "J/S",
							Measurements: []model.SizeMeasurement{
								{Name: "胸囲", Value: "110cm"},
								{Name: "うしろ着丈", Value: "64cm"},
							},
						},
					},
				},
				CoordinatedProducts: []model.CoordinatedProduct{
					{
						Sequence:      1,
						ProductID:     "KS4816",
						ModelNumber:   "DD810",
						Name:          "ルーズソックス",
						OriginalPrice: 2750,
						PriceDisplay:  "¥2,750 (税込)",
						ImageURL:      "https://assets.adidas.com/ctl1.jpg",
						ProductURL:    "https://www.adidas.jp/loose-socks/KS4816.html",
					},
				},
				SpecialFunctions: []model.SpecialFunction{
					{Name: "クライマクール", Description: "涼しくドライに保つ", Source: "pdp-story"},
				},
				ReviewSummary: model.ReviewSummary{
					OverallRating:   4.9,
					ReviewCount:     1,
					RecommendedRate: 100,
					FitRating:       "3.35 / 5 (フィット感)",
					LengthRating:    "3.00 / 5 (長さ)",
					QualityRating:   "4.85 / 5 (品質)",
					ComfortRating:   "4.90 / 5 (幅)",
				},
				Reviews: []model.Review{
					{
						Sequence:      1,
						ReviewID:      "r1",
						Date:          "2025年5月21日",
						Rating:        5,
						Title:         "最高",
						Description:   "とても気に入りました",
						ReviewerID:    "shi07",
						IsRecommended: true,
					},
				},
				Keywords:    []string{"オリジナルス", "ウェア・服", "アウター"},
				KeywordsCSV: "オリジナルス, ウェア・服, アウター",
			},
		},
	}

	if err := ExportExcel(res, outPath); err != nil {
		t.Fatalf("ExportExcel failed: %v", err)
	}

	f, err := excelize.OpenFile(outPath)
	if err != nil {
		t.Fatalf("OpenFile failed: %v", err)
	}
	defer func() { _ = f.Close() }()

	wantSheets := []string{"Summary", "Products", "Size_Tables", "Coordinated_Products", "Reviews", "Special_Functions"}
	gotSheets := f.GetSheetList()
	if len(gotSheets) != len(wantSheets) {
		t.Fatalf("sheets = %v, want %v", gotSheets, wantSheets)
	}
	for i, s := range wantSheets {
		if gotSheets[i] != s {
			t.Errorf("sheet[%d] = %q, want %q", i, gotSheets[i], s)
		}
	}

	// Verify Keywords CSV in Products sheet (column AB, row 2)
	kw, err := f.GetCellValue("Products", "AB2")
	if err != nil {
		t.Fatalf("get Keywords cell: %v", err)
	}
	if kw != "オリジナルス, ウェア・服, アウター" {
		t.Errorf("Products!AB2 = %q, want comma-separated KWs", kw)
	}

	// Verify Size_Tables sequence preservation
	rows, err := f.GetRows("Size_Tables")
	if err != nil {
		t.Fatalf("get Size_Tables rows: %v", err)
	}
	if len(rows) != 3 { // header + 2 size rows
		t.Fatalf("Size_Tables row count = %d, want 3", len(rows))
	}
	if rows[1][3] != "1" || rows[1][4] != "J/XS" || rows[1][5] != "108cm" || rows[1][6] != "62cm" {
		t.Errorf("unexpected Size_Tables row 1: %v", rows[1])
	}
	if rows[2][3] != "2" || rows[2][4] != "J/S" || rows[2][5] != "110cm" || rows[2][6] != "64cm" {
		t.Errorf("unexpected Size_Tables row 2: %v", rows[2])
	}
}
