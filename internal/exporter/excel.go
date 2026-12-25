package exporter

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sojib/adidas-crawler/internal/model"
	"github.com/xuri/excelize/v2"
)

const maxExcelCellLen = 32000

// Preferred ordering for common Adidas JP garment measurement columns.
// Any additional measurement columns discovered during crawling are appended dynamically.
var preferredMeasurementOrder = []string{
	"胸囲",
	"うしろ着丈",
	"着丈",
	"袖丈",
	"袖口幅",
	"肩幅",
	"ウエスト",
	"股下",
	"股上",
	"ヒップ",
	"裾回り",
}

// ExportExcel generates a formatted, multi-sheet .xlsx workbook containing all acquired product data.
func ExportExcel(res *model.CrawlResult, outPath string) error {
	if res == nil {
		return fmt.Errorf("crawl result is nil")
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	styles, err := createStyles(f)
	if err != nil {
		return fmt.Errorf("create workbook styles: %w", err)
	}

	// Rename default Sheet1 to Summary
	if err := f.SetSheetName("Sheet1", "Summary"); err != nil {
		return err
	}

	sheets := []string{
		"Products",
		"Size_Tables",
		"Coordinated_Products",
		"Reviews",
		"Special_Functions",
	}
	for _, s := range sheets {
		if _, err := f.NewSheet(s); err != nil {
			return err
		}
	}

	if err := writeSummarySheet(f, res, styles); err != nil {
		return fmt.Errorf("write Summary sheet: %w", err)
	}
	if err := writeProductsSheet(f, res.Products, styles); err != nil {
		return fmt.Errorf("write Products sheet: %w", err)
	}
	if err := writeSizeTablesSheet(f, res.Products, styles); err != nil {
		return fmt.Errorf("write Size_Tables sheet: %w", err)
	}
	if err := writeCoordinatedSheet(f, res.Products, styles); err != nil {
		return fmt.Errorf("write Coordinated_Products sheet: %w", err)
	}
	if err := writeReviewsSheet(f, res.Products, styles); err != nil {
		return fmt.Errorf("write Reviews sheet: %w", err)
	}
	if err := writeSpecialFunctionsSheet(f, res.Products, styles); err != nil {
		return fmt.Errorf("write Special_Functions sheet: %w", err)
	}

	// Activate Products or Summary first (Summary gives immediate overview)
	idx, err := f.GetSheetIndex("Summary")
	if err == nil && idx >= 0 {
		f.SetActiveSheet(idx)
	}

	if err := f.SaveAs(outPath); err != nil {
		return fmt.Errorf("save excel file %s: %w", outPath, err)
	}
	return nil
}

type workbookStyles struct {
	title    int
	section  int
	header   int
	cell     int
	cellWrap int
	numInt   int
	numDec   int
	currency int
	percent  int
	link     int
	label    int
}

func createStyles(f *excelize.File) (workbookStyles, error) {
	border := []excelize.Border{
		{Type: "left", Color: "D9E1F2", Style: 1},
		{Type: "right", Color: "D9E1F2", Style: 1},
		{Type: "top", Color: "D9E1F2", Style: 1},
		{Type: "bottom", Color: "D9E1F2", Style: 1},
	}

	var s workbookStyles
	var err error

	if s.title, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 15, Color: "1F4E78"},
		Alignment: &excelize.Alignment{Vertical: "center"},
	}); err != nil {
		return s, err
	}

	if s.section, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11, Color: "1F4E78"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"E9EFF7"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center"},
		Border:    border,
	}); err != nil {
		return s, err
	}

	if s.header, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"1F4E78"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border:    border,
	}); err != nil {
		return s, err
	}

	if s.cell, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10},
		Alignment: &excelize.Alignment{Vertical: "top"},
		Border:    border,
	}); err != nil {
		return s, err
	}

	if s.cellWrap, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10},
		Alignment: &excelize.Alignment{Vertical: "top", WrapText: true},
		Border:    border,
	}); err != nil {
		return s, err
	}

	if s.numInt, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10},
		NumFmt:    3, // #,##0
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "top"},
		Border:    border,
	}); err != nil {
		return s, err
	}

	if s.numDec, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10},
		NumFmt:    2, // 0.00
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "top"},
		Border:    border,
	}); err != nil {
		return s, err
	}

	currFmt := "¥#,##0"
	if s.currency, err = f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 10},
		CustomNumFmt: &currFmt,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "top"},
		Border:       border,
	}); err != nil {
		return s, err
	}

	pctFmt := `0.0"%"`
	if s.percent, err = f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 10},
		CustomNumFmt: &pctFmt,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "top"},
		Border:       border,
	}); err != nil {
		return s, err
	}

	if s.link, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "0563C1", Underline: "single"},
		Alignment: &excelize.Alignment{Vertical: "top"},
		Border:    border,
	}); err != nil {
		return s, err
	}

	if s.label, err = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "222222"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"F7F9FC"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "top"},
		Border:    border,
	}); err != nil {
		return s, err
	}

	return s, nil
}

func writeSummarySheet(f *excelize.File, res *model.CrawlResult, st workbookStyles) error {
	const sheet = "Summary"

	var (
		withSizeTable     int
		withGarmentTable  int
		totalSizeRows     int
		withCTL           int
		totalCTL          int
		withReviews       int
		totalReviews      int
		withSpecialFuncs  int
		totalSpecialFuncs int
	)
	for _, p := range res.Products {
		if p.SizeTable != nil && len(p.SizeTable.Rows) > 0 {
			withSizeTable++
			if p.SizeTable.ChartType == "実寸サイズ" {
				withGarmentTable++
			}
			totalSizeRows += len(p.SizeTable.Rows)
		}
		if len(p.CoordinatedProducts) > 0 {
			withCTL++
			totalCTL += len(p.CoordinatedProducts)
		}
		if len(p.Reviews) > 0 {
			withReviews++
			totalReviews += len(p.Reviews)
		}
		if len(p.SpecialFunctions) > 0 {
			withSpecialFuncs++
			totalSpecialFuncs += len(p.SpecialFunctions)
		}
	}

	_ = f.SetCellValue(sheet, "A1", "ADIDAS Japan Men's Product Crawl Report")
	_ = f.SetCellStyle(sheet, "A1", "A1", st.title)
	_ = f.SetRowHeight(sheet, 1, 28)

	metaRows := [][2]any{
		{"Crawled At", res.CrawledAt.Format("2006-01-02 15:04:05 MST")},
		{"Original Requirement URL", "https://shop.adidas.jp/men/ (redirects to https://www.adidas.jp/men)"},
		{"Crawled Section URL", res.TargetURL},
		{"Taxonomy Query", res.Query},
		{"Total Products Crawled", len(res.Products)},
		{"Products with Size Table", fmt.Sprintf("%d (実寸サイズ Garment Measurement: %d)", withSizeTable, withGarmentTable)},
		{"Total Size Table Rows (Size Sequences)", totalSizeRows},
		{"Products with Coordinated Items (CTL)", fmt.Sprintf("%d (%d total items)", withCTL, totalCTL)},
		{"Products with User Reviews", fmt.Sprintf("%d (%d total reviews)", withReviews, totalReviews)},
		{"Products with Special Functions / Technologies", fmt.Sprintf("%d (%d total entries)", withSpecialFuncs, totalSpecialFuncs)},
	}

	_ = f.SetCellValue(sheet, "A3", "1. Crawl Summary")
	_ = f.SetCellStyle(sheet, "A3", "B3", st.section)
	row := 4
	for _, kv := range metaRows {
		_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", row), kv[0])
		_ = f.SetCellValue(sheet, fmt.Sprintf("B%d", row), kv[1])
		_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), st.label)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), st.cellWrap)
		row++
	}

	row++
	_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "2. Workbook Structure & Data Organization (Linked by Product ID)")
	_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("B%d", row), st.section)
	row++

	sheetGuide := [][2]string{
		{"Products", "1 row per product: URL, Breadcrumb, Category, Name, Pricing, Image URLs, Available Sizes, Sense of Size, Description (Title, General, Itemization), Size Table Summary, Special Functions, Rating Summary & Sub-ratings (Fit, Length, Quality, Comfort), and all Keywords (comma-separated in a single column)."},
		{"Size_Tables", "Normalized size chart table preserving exact size sequence (Size Sequence = 1, 2, 3...) and every measurement (胸囲/Chest, うしろ着丈/Back length, 袖丈, ウエスト, 股下, etc.) per product."},
		{"Coordinated_Products", "1-to-many table of 'Let's complete the coordination' (Complete the Look) items linked to Source Product ID: Name, Pricing, Product Number, Image URL, Product Page URL."},
		{"Reviews", "1-to-many table of individual user reviews linked to Product ID: Date, Rating, Review Title, Review Description, Reviewer ID, Recommendation."},
		{"Special_Functions", "Normalized list of special functions / technologies and their descriptions (from CMS pdp-story 搭載機能 and product technology attributes)."},
	}
	for _, sg := range sheetGuide {
		_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", row), sg[0])
		_ = f.SetCellValue(sheet, fmt.Sprintf("B%d", row), sg[1])
		_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), st.label)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), st.cellWrap)
		_ = f.SetRowHeight(sheet, row, 34)
		row++
	}

	row++
	_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "3. Technical Notes on ADIDAS Japan Site Redesign")
	_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("B%d", row), st.section)
	row++
	notes := [][2]string{
		{"Domain Migration", "https://shop.adidas.jp/men/ permanently redirects (HTTP 301) to https://www.adidas.jp/men (Adidas Next.js storefront)."},
		{"Size Table Focus", "Crawled Men's Clothing (メンズ-ウェア・服) so that nearly every product includes the product-specific garment measurement table (実寸サイズ: 胸囲, うしろ着丈, etc.), whereas footwear returns size-chart-NA."},
		{"Keywords (KWs)", "The redesigned www.adidas.jp PDP no longer renders a bottom tag cloud widget; Keywords are assembled from product metadata, breadcrumbs, taxonomy categories, sport, product types, technologies, and attributes, stored comma-separated in a single column."},
		{"Sub-Ratings Note", "Bazaarvoice secondary ratings return Fit, Length, Quality, and Comfort. On adidas.jp, the Comfort key is currently labeled '幅' in Japanese API metadata; its numeric rating is preserved in the Comfort Rating column."},
	}
	for _, n := range notes {
		_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", row), n[0])
		_ = f.SetCellValue(sheet, fmt.Sprintf("B%d", row), n[1])
		_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), st.label)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), st.cellWrap)
		_ = f.SetRowHeight(sheet, row, 34)
		row++
	}

	_ = f.SetColWidth(sheet, "A", "A", 38)
	_ = f.SetColWidth(sheet, "B", "B", 110)
	return nil
}

func writeProductsSheet(f *excelize.File, products []model.Product, st workbookStyles) error {
	const sheet = "Products"

	headers := []string{
		"No.",
		"Product ID",
		"Model Number",
		"Product URL",
		"Breadcrumb (Category)",
		"Category",
		"Product Name",
		"Color",
		"Standard Price (JPY)",
		"Sale Price (JPY)",
		"Pricing",
		"Image URLs",
		"Available Sizes",
		"All Listed Sizes",
		"Sense of the Size",
		"Title of Description",
		"General Description",
		"General Description (Itemization)",
		"Size Table (Ordered Sequence)",
		"Special Function & Description",
		"Overall Rating",
		"Number of Reviews",
		"Recommended Rate (%)",
		"Rating: Sense of Fitting",
		"Rating: Appropriation of Length",
		"Rating: Quality of Material",
		"Rating: Comfort",
		"Keywords (KWs)",
	}

	if err := writeHeaderRow(f, sheet, headers, st.header); err != nil {
		return err
	}

	for i, p := range products {
		rowIdx := i + 2

		bulletDesc := ""
		if len(p.DescriptionItems) > 0 {
			lines := make([]string, len(p.DescriptionItems))
			for idx, item := range p.DescriptionItems {
				lines[idx] = "• " + item
			}
			bulletDesc = strings.Join(lines, "\n")
		}

		sizeSummary := ""
		if p.SizeTable != nil {
			sizeSummary = p.SizeTable.FormatSequenceSummary()
		}

		specialFuncStr := formatSpecialFunctions(p.SpecialFunctions)

		values := []any{
			i + 1,
			p.ProductID,
			p.ModelNumber,
			p.URL,
			p.Breadcrumb,
			p.Category,
			p.Name,
			p.Color,
			zeroToBlank(p.StandardPrice),
			zeroToBlank(p.SalePrice),
			p.PriceDisplay,
			truncateCell(strings.Join(p.ImageURLs, "\n")),
			strings.Join(p.AvailableSizes, ", "),
			strings.Join(p.AllSizes, ", "),
			p.SenseOfSize,
			p.DescriptionTitle,
			truncateCell(p.GeneralDescription),
			truncateCell(bulletDesc),
			truncateCell(sizeSummary),
			truncateCell(specialFuncStr),
			zeroToBlank(p.ReviewSummary.OverallRating),
			p.ReviewSummary.ReviewCount,
			zeroToBlank(p.ReviewSummary.RecommendedRate),
			p.ReviewSummary.FitRating,
			p.ReviewSummary.LengthRating,
			p.ReviewSummary.QualityRating,
			p.ReviewSummary.ComfortRating,
			truncateCell(p.KeywordsCSV),
		}

		for colIdx, val := range values {
			cellRef, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx)
			_ = f.SetCellValue(sheet, cellRef, val)

			switch colIdx {
			case 0, 21:
				_ = f.SetCellStyle(sheet, cellRef, cellRef, st.numInt)
			case 3:
				if p.URL != "" {
					_ = f.SetCellHyperLink(sheet, cellRef, p.URL, "External")
					_ = f.SetCellStyle(sheet, cellRef, cellRef, st.link)
				} else {
					_ = f.SetCellStyle(sheet, cellRef, cellRef, st.cell)
				}
			case 8, 9:
				_ = f.SetCellStyle(sheet, cellRef, cellRef, st.currency)
			case 20:
				_ = f.SetCellStyle(sheet, cellRef, cellRef, st.numDec)
			case 22:
				_ = f.SetCellStyle(sheet, cellRef, cellRef, st.percent)
			case 4, 11, 12, 13, 14, 15, 16, 17, 18, 19, 27:
				_ = f.SetCellStyle(sheet, cellRef, cellRef, st.cellWrap)
			default:
				_ = f.SetCellStyle(sheet, cellRef, cellRef, st.cell)
			}
		}
	}

	widths := map[string]float64{
		"A": 6, "B": 13, "C": 13, "D": 36, "E": 32, "F": 24, "G": 34, "H": 14,
		"I": 16, "J": 15, "K": 26, "L": 42, "M": 26, "N": 26, "O": 30,
		"P": 32, "Q": 46, "R": 42, "S": 54, "T": 34,
		"U": 13, "V": 14, "W": 16, "X": 22, "Y": 22, "Z": 22, "AA": 22, "AB": 46,
	}
	applyColWidths(f, sheet, widths)
	return finalizeDataSheet(f, sheet, len(headers), len(products)+1)
}

func writeSizeTablesSheet(f *excelize.File, products []model.Product, st workbookStyles) error {
	const sheet = "Size_Tables"

	// Build deterministic ordered measurement columns across all products
	measurementCols := collectOrderedMeasurements(products)

	headers := []string{
		"Product ID",
		"Product Name",
		"Size Chart Type",
		"Size Sequence",
		"Size",
	}
	headers = append(headers, measurementCols...)
	headers = append(headers, "All Measurements (Ordered Sequence)")

	if err := writeHeaderRow(f, sheet, headers, st.header); err != nil {
		return err
	}

	rowIdx := 2
	for _, p := range products {
		if p.SizeTable == nil || len(p.SizeTable.Rows) == 0 {
			continue
		}
		for _, sr := range p.SizeTable.Rows {
			mMap := sr.MeasurementMap()

			col := 1
			set := func(val any, styleID int) {
				cellRef, _ := excelize.CoordinatesToCellName(col, rowIdx)
				_ = f.SetCellValue(sheet, cellRef, val)
				_ = f.SetCellStyle(sheet, cellRef, cellRef, styleID)
				col++
			}

			set(p.ProductID, st.cell)
			set(p.Name, st.cellWrap)
			set(p.SizeTable.ChartType, st.cell)
			set(sr.Sequence, st.numInt)
			set(sr.Size, st.label)

			for _, mName := range measurementCols {
				set(mMap[mName], st.cell)
			}
			set(sr.FormatOrdered(), st.cellWrap)
			rowIdx++
		}
	}

	_ = f.SetColWidth(sheet, "A", "A", 14)
	_ = f.SetColWidth(sheet, "B", "B", 34)
	_ = f.SetColWidth(sheet, "C", "C", 16)
	_ = f.SetColWidth(sheet, "D", "D", 14)
	_ = f.SetColWidth(sheet, "E", "E", 12)
	for i := range measurementCols {
		colName, _ := excelize.ColumnNumberToName(6 + i)
		_ = f.SetColWidth(sheet, colName, colName, 14)
	}
	lastCol, _ := excelize.ColumnNumberToName(len(headers))
	_ = f.SetColWidth(sheet, lastCol, lastCol, 52)

	return finalizeDataSheet(f, sheet, len(headers), rowIdx-1)
}

func writeCoordinatedSheet(f *excelize.File, products []model.Product, st workbookStyles) error {
	const sheet = "Coordinated_Products"

	headers := []string{
		"Source Product ID",
		"Source Product Name",
		"Sequence",
		"Coordinated Product Name",
		"Pricing",
		"Original Price (JPY)",
		"Sale Price (JPY)",
		"Product Number",
		"Model Number",
		"Image URL",
		"Product Page URL",
	}

	if err := writeHeaderRow(f, sheet, headers, st.header); err != nil {
		return err
	}

	rowIdx := 2
	for _, p := range products {
		for _, cp := range p.CoordinatedProducts {
			values := []any{
				p.ProductID,
				p.Name,
				cp.Sequence,
				cp.Name,
				cp.PriceDisplay,
				zeroToBlank(cp.OriginalPrice),
				zeroToBlank(cp.SalePrice),
				cp.ProductID,
				cp.ModelNumber,
				cp.ImageURL,
				cp.ProductURL,
			}
			for colIdx, val := range values {
				cellRef, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx)
				_ = f.SetCellValue(sheet, cellRef, val)
				switch colIdx {
				case 2:
					_ = f.SetCellStyle(sheet, cellRef, cellRef, st.numInt)
				case 5, 6:
					_ = f.SetCellStyle(sheet, cellRef, cellRef, st.currency)
				case 10:
					if cp.ProductURL != "" {
						_ = f.SetCellHyperLink(sheet, cellRef, cp.ProductURL, "External")
						_ = f.SetCellStyle(sheet, cellRef, cellRef, st.link)
					} else {
						_ = f.SetCellStyle(sheet, cellRef, cellRef, st.cell)
					}
				case 1, 3, 9:
					_ = f.SetCellStyle(sheet, cellRef, cellRef, st.cellWrap)
				default:
					_ = f.SetCellStyle(sheet, cellRef, cellRef, st.cell)
				}
			}
			rowIdx++
		}
	}

	applyColWidths(f, sheet, map[string]float64{
		"A": 18, "B": 32, "C": 10, "D": 32, "E": 24,
		"F": 16, "G": 15, "H": 16, "I": 14, "J": 44, "K": 44,
	})
	return finalizeDataSheet(f, sheet, len(headers), rowIdx-1)
}

func writeReviewsSheet(f *excelize.File, products []model.Product, st workbookStyles) error {
	const sheet = "Reviews"

	headers := []string{
		"Product ID",
		"Model Number",
		"Product Name",
		"Review Sequence",
		"Date",
		"Rating",
		"Review Title",
		"Review Description",
		"Reviewer ID",
		"Recommended",
	}

	if err := writeHeaderRow(f, sheet, headers, st.header); err != nil {
		return err
	}

	rowIdx := 2
	for _, p := range products {
		for _, rev := range p.Reviews {
			rec := "No"
			if rev.IsRecommended {
				rec = "Yes"
			}
			values := []any{
				p.ProductID,
				p.ModelNumber,
				p.Name,
				rev.Sequence,
				rev.Date,
				rev.Rating,
				truncateCell(rev.Title),
				truncateCell(rev.Description),
				rev.ReviewerID,
				rec,
			}
			for colIdx, val := range values {
				cellRef, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx)
				_ = f.SetCellValue(sheet, cellRef, val)
				switch colIdx {
				case 3, 5:
					_ = f.SetCellStyle(sheet, cellRef, cellRef, st.numInt)
				case 2, 6, 7:
					_ = f.SetCellStyle(sheet, cellRef, cellRef, st.cellWrap)
				default:
					_ = f.SetCellStyle(sheet, cellRef, cellRef, st.cell)
				}
			}
			rowIdx++
		}
	}

	applyColWidths(f, sheet, map[string]float64{
		"A": 14, "B": 14, "C": 32, "D": 15, "E": 16,
		"F": 10, "G": 28, "H": 60, "I": 20, "J": 14,
	})
	return finalizeDataSheet(f, sheet, len(headers), rowIdx-1)
}

func writeSpecialFunctionsSheet(f *excelize.File, products []model.Product, st workbookStyles) error {
	const sheet = "Special_Functions"

	headers := []string{
		"Product ID",
		"Product Name",
		"Special Function / Technology",
		"Description",
		"Source",
	}

	if err := writeHeaderRow(f, sheet, headers, st.header); err != nil {
		return err
	}

	rowIdx := 2
	for _, p := range products {
		for _, sf := range p.SpecialFunctions {
			values := []any{
				p.ProductID,
				p.Name,
				sf.Name,
				truncateCell(sf.Description),
				sf.Source,
			}
			for colIdx, val := range values {
				cellRef, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx)
				_ = f.SetCellValue(sheet, cellRef, val)
				if colIdx == 1 || colIdx == 2 || colIdx == 3 {
					_ = f.SetCellStyle(sheet, cellRef, cellRef, st.cellWrap)
				} else {
					_ = f.SetCellStyle(sheet, cellRef, cellRef, st.cell)
				}
			}
			rowIdx++
		}
	}

	applyColWidths(f, sheet, map[string]float64{
		"A": 14, "B": 34, "C": 30, "D": 64, "E": 24,
	})
	return finalizeDataSheet(f, sheet, len(headers), rowIdx-1)
}

func writeHeaderRow(f *excelize.File, sheet string, headers []string, styleID int) error {
	for i, h := range headers {
		cellRef, err := excelize.CoordinatesToCellName(i+1, 1)
		if err != nil {
			return err
		}
		if err := f.SetCellValue(sheet, cellRef, h); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, cellRef, cellRef, styleID); err != nil {
			return err
		}
	}
	return f.SetRowHeight(sheet, 1, 28)
}

func finalizeDataSheet(f *excelize.File, sheet string, numCols, lastRow int) error {
	if lastRow < 1 {
		lastRow = 1
	}
	lastCol, err := excelize.ColumnNumberToName(numCols)
	if err != nil {
		return err
	}
	if err := f.AutoFilter(sheet, fmt.Sprintf("A1:%s%d", lastCol, lastRow), nil); err != nil {
		return err
	}
	return f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		YSplit:      1,
		TopLeftCell: "A2",
		ActivePane:  "bottomLeft",
	})
}

func collectOrderedMeasurements(products []model.Product) []string {
	present := make(map[string]bool)
	var discovered []string

	for _, p := range products {
		if p.SizeTable == nil {
			continue
		}
		for _, name := range p.SizeTable.MeasurementNames {
			if !present[name] {
				present[name] = true
				discovered = append(discovered, name)
			}
		}
	}

	var ordered []string
	added := make(map[string]bool)
	for _, pref := range preferredMeasurementOrder {
		if present[pref] && !added[pref] {
			ordered = append(ordered, pref)
			added[pref] = true
		}
	}
	for _, name := range discovered {
		if !added[name] {
			ordered = append(ordered, name)
			added[name] = true
		}
	}
	return ordered
}

func formatSpecialFunctions(funcs []model.SpecialFunction) string {
	if len(funcs) == 0 {
		return ""
	}
	lines := make([]string, 0, len(funcs))
	for _, sf := range funcs {
		if sf.Description != "" {
			lines = append(lines, fmt.Sprintf("%s: %s", sf.Name, sf.Description))
		} else {
			lines = append(lines, sf.Name)
		}
	}
	return strings.Join(lines, "\n")
}

func applyColWidths(f *excelize.File, sheet string, widths map[string]float64) {
	for col, w := range widths {
		_ = f.SetColWidth(sheet, col, col, w)
	}
}

func zeroToBlank(v float64) any {
	if v == 0 {
		return ""
	}
	return v
}

func truncateCell(s string) string {
	r := []rune(s)
	if len(r) <= maxExcelCellLen {
		return s
	}
	return string(r[:maxExcelCellLen]) + "..."
}
