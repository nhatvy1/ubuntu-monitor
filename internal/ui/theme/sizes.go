package theme

// Kích thước & cỡ chữ toàn bộ giao diện — chỉnh ở đây là áp dụng khắp app.
// Dùng var (global) để sửa nhanh hoặc thay đổi lúc runtime nếu cần.
var (
	// --- Typography: cửa sổ chính ---
	FontBody         float32 = 18 // chữ mặc định
	FontTab          float32 = 18 // chữ trên tab CPU / Memory / Disk
	FontCaption      float32 = 13 // caption, legend
	FontTitle        float32 = 16 // tiêu đề
	FontValue        float32 = 26 // số lớn (Stat)
	FontTableName    float32 = 20 // tên ứng dụng trong bảng
	FontTableValue   float32 = 20 // số liệu trong bảng (mono)
	FontTableHeader  float32 = 18 // tiêu đề cột bảng
	FontSummaryLabel float32 = 14 // nhãn panel tổng quan
	FontSummaryValue float32 = 18 // giá trị panel tổng quan (mono)
	FontChartTitle   float32 = 18 // tiêu đề biểu đồ
	FontFooter       float32 = 20 // footer
	FontIconLetter   float32 = 18 // chữ cái trên icon fallback

	// --- Typography: quick-view tray ---
	FontQuickTitle   float32 = 15
	FontQuickHeading float32 = 14
	FontQuickLabel   float32 = 14
	FontQuickValue   float32 = 14
	FontQuickCaption float32 = 12
	FontQuickName    float32 = 14
	FontQuickNumber  float32 = 13.5

	// --- Fyne theme sizes (Entry/Search, Button, ...) ---
	ThemeTextSize        float32 = 16
	ThemeCaptionTextSize float32 = 13
	ThemeSubheadingSize  float32 = 17
	ThemeHeadingSize     float32 = 24
	ThemeInputRadius     float32 = 12

	// --- Kích thước layout: tăng font nhớ tăng mấy cái này cho khỏi chật ---
	TableRowHeight    float32 = 36
	TableHeaderHeight float32 = 34
	TableIconSize     float32 = 20
	TableHPad         float32 = 14
	TableColGap       float32 = 12

	SummaryHeight     float32 = 190
	SummaryRowHeight  float32 = 21
	SummaryLeftWidth  float32 = 270
	SummaryRightWidth float32 = 282
	SummaryPanelPad   float32 = 24

	// --- Toolbar / segmented tabs / search ---
	ToolbarHeight float32 = 72
	ToolbarPadY   float32 = 12
	ToolbarPadX   float32 = 16

	SegmentedHeight float32 = 46
	SegmentedWidth  float32 = 132
	SegmentPadding  float32 = 4
	SegmentedRadius float32 = 14

	SearchWidth  float32 = 300
	SearchHeight float32 = 46

	QuickWidth      float32 = 392
	QuickHeight     float32 = 456
	QuickRowHeight  float32 = 32
	QuickIconSize   float32 = 20
	QuickCPUColumnW float32 = 58
	QuickMemColumnW float32 = 82
)
