package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

type palette struct {
	bg      walk.Color
	panel   walk.Color
	card    walk.Color
	text    walk.Color
	muted   walk.Color
	accent  walk.Color
	success walk.Color
	danger  walk.Color
	warning walk.Color
	row     walk.Color
	rowAlt  walk.Color
}

type appConfig struct {
	DarkMode bool `json:"darkMode"`
}

var lightUI = palette{
	bg:      walk.RGB(242, 245, 249),
	panel:   walk.RGB(255, 255, 255),
	card:    walk.RGB(248, 251, 255),
	text:    walk.RGB(24, 32, 44),
	muted:   walk.RGB(100, 116, 139),
	accent:  walk.RGB(37, 99, 235),
	success: walk.RGB(22, 163, 74),
	danger:  walk.RGB(220, 38, 38),
	warning: walk.RGB(202, 138, 4),
	row:     walk.RGB(255, 255, 255),
	rowAlt:  walk.RGB(247, 250, 254),
}

var darkUI = palette{
	bg:      walk.RGB(15, 23, 42),
	panel:   walk.RGB(30, 41, 59),
	card:    walk.RGB(39, 52, 72),
	text:    walk.RGB(241, 245, 249),
	muted:   walk.RGB(148, 163, 184),
	accent:  walk.RGB(96, 165, 250),
	success: walk.RGB(74, 222, 128),
	danger:  walk.RGB(248, 113, 113),
	warning: walk.RGB(250, 204, 21),
	row:     walk.RGB(30, 41, 59),
	rowAlt:  walk.RGB(39, 52, 72),
}

type LTakipApp struct {
	mainWindow *walk.MainWindow
	dataPath   string
	configPath string
	config     appConfig
	ui         palette
	data       DataStore

	model        *recordTableModel
	table        *walk.TableView
	incomeLabel  *walk.Label
	expenseLabel *walk.Label
	salaryLabel  *walk.Label
	netLabel     *walk.Label
	reportLabel  *walk.Label
	countLabel   *walk.Label
	statusLabel  *walk.Label
}

type recordTableModel struct {
	walk.TableModelBase
	records []Record
}

func (m *recordTableModel) RowCount() int {
	return len(m.records)
}

func (m *recordTableModel) Value(row, col int) interface{} {
	record := m.records[row]
	switch col {
	case 0:
		return typeLabel(record.Type)
	case 1:
		return formatMoney(record.Amount)
	case 2:
		return shorten(record.Description, 64)
	case 3:
		return record.Date
	default:
		return ""
	}
}

func (m *recordTableModel) SetRecords(records []Record) {
	m.records = records
	m.PublishRowsReset()
}

func NewLTakipApp(dataPath string) *LTakipApp {
	configPath := filepath.Join(filepath.Dir(dataPath), "config.json")
	config := loadConfig(configPath)
	activeUI := lightUI
	if config.DarkMode {
		activeUI = darkUI
	}

	data, err := LoadData(dataPath)
	if err != nil {
		data = DataStore{Records: []Record{}}
	}
	if saveErr := SaveData(dataPath, data); err == nil && saveErr != nil {
		err = saveErr
	}

	lt := &LTakipApp{
		dataPath:   dataPath,
		configPath: configPath,
		config:     config,
		ui:         activeUI,
		data:       data,
		model:      &recordTableModel{records: data.Records},
	}

	if buildErr := lt.build(); buildErr != nil {
		log.Fatalf("arayuz baslatilamadi: %v", buildErr)
	}
	lt.applyWindowIcon()
	lt.refresh()

	if err != nil {
		walk.MsgBox(lt.mainWindow, "LTakip", fmt.Sprintf("data.json okunamadi:\n%v", err), walk.MsgBoxIconWarning)
	}

	return lt
}

func (l *LTakipApp) Run() {
	l.mainWindow.Show()
	_ = l.mainWindow.Activate()
	l.mainWindow.Run()
}

func (l *LTakipApp) build() error {
	return MainWindow{
		AssignTo:   &l.mainWindow,
		Title:      "LTakip Yazilimi 1.0",
		Size:       Size{Width: 980, Height: 620},
		MinSize:    Size{Width: 860, Height: 560},
		Background: SolidColorBrush{Color: l.ui.bg},
		Font:       Font{Family: "Segoe UI", PointSize: 10},
		Layout:     VBox{Margins: Margins{Left: 14, Top: 12, Right: 14, Bottom: 10}, Spacing: 10},
		Children: []Widget{
			l.header(),
			l.summaryRow(),
			l.reportBar(),
			l.toolbar(),
			l.recordsTable(),
			l.footer(),
		},
	}.Create()
}

func (l *LTakipApp) applyWindowIcon() {
	icon, err := walk.NewIconFromResourceId(2)
	if err != nil {
		iconPath := filepath.Join(filepath.Dir(l.dataPath), "profil.ico")
		icon, err = walk.NewIconFromFile(iconPath)
		if err != nil {
			log.Printf("profil.ico yuklenemedi: %v", err)
			return
		}
	}
	if err := l.mainWindow.SetIcon(icon); err != nil {
		log.Printf("pencere iconu set edilemedi: %v", err)
	}
}

func (l *LTakipApp) header() Widget {
	return Composite{
		Background: SolidColorBrush{Color: l.ui.bg},
		Layout:     HBox{MarginsZero: true, Spacing: 10},
		Children: []Widget{
			Composite{
				StretchFactor: 1,
				Background:    SolidColorBrush{Color: l.ui.bg},
				Layout:        VBox{MarginsZero: true, Spacing: 2},
				Children: []Widget{
					Label{Text: "LTakip", TextColor: l.ui.text, Font: Font{Family: "Segoe UI", PointSize: 18, Bold: true}},
					Label{Text: "Gelir, gider ve isci maas takibi", TextColor: l.ui.muted},
				},
			},
			PushButton{Text: l.themeButtonText(), MinSize: Size{Width: 106, Height: 30}, OnClicked: l.toggleTheme},
			Label{AssignTo: &l.countLabel, Text: "0 kayit", TextColor: l.ui.muted},
		},
	}
}

func (l *LTakipApp) summaryRow() Widget {
	return Composite{
		Background: SolidColorBrush{Color: l.ui.bg},
		Layout:     Grid{Columns: 4, Spacing: 10, MarginsZero: true},
		Children: []Widget{
			l.summaryCard("Toplam Gelir", &l.incomeLabel, l.ui.success),
			l.summaryCard("Toplam Gider", &l.expenseLabel, l.ui.danger),
			l.summaryCard("Isci Maaslari", &l.salaryLabel, l.ui.warning),
			l.summaryCard("Net Bakiye", &l.netLabel, l.ui.accent),
		},
	}
}

func (l *LTakipApp) summaryCard(title string, assignTo **walk.Label, valueColor walk.Color) Widget {
	return Composite{
		Background: SolidColorBrush{Color: l.ui.panel},
		Layout:     VBox{Margins: Margins{Left: 14, Top: 10, Right: 14, Bottom: 10}, Spacing: 4},
		Children: []Widget{
			Label{Text: title, TextColor: l.ui.muted},
			Label{AssignTo: assignTo, Text: "0.00 TL", TextColor: valueColor, Font: Font{Family: "Segoe UI", PointSize: 16, Bold: true}},
		},
	}
}

func (l *LTakipApp) reportBar() Widget {
	return Composite{
		Background: SolidColorBrush{Color: l.ui.panel},
		Layout:     HBox{Margins: Margins{Left: 12, Top: 9, Right: 12, Bottom: 9}, Spacing: 8},
		Children: []Widget{
			Label{Text: "Rapor", TextColor: l.ui.text, Font: Font{Family: "Segoe UI", PointSize: 11, Bold: true}},
			Label{AssignTo: &l.reportLabel, Text: "Hazirlaniyor", TextColor: l.ui.muted, StretchFactor: 1, EllipsisMode: EllipsisEnd},
		},
	}
}

func (l *LTakipApp) toolbar() Widget {
	return Composite{
		Background: SolidColorBrush{Color: l.ui.panel},
		Layout:     HBox{Margins: Margins{Left: 12, Top: 10, Right: 12, Bottom: 10}, Spacing: 8},
		Children: []Widget{
			PushButton{Text: "+ Gelir", MinSize: Size{Width: 92, Height: 32}, OnClicked: func() { l.showRecordDialog(TypeIncome) }},
			PushButton{Text: "+ Gider", MinSize: Size{Width: 92, Height: 32}, OnClicked: func() { l.showRecordDialog(TypeExpense) }},
			PushButton{Text: "+ Maas", MinSize: Size{Width: 92, Height: 32}, OnClicked: func() { l.showRecordDialog(TypeSalary) }},
			PushButton{Text: "Secili Sil", MinSize: Size{Width: 92, Height: 32}, OnClicked: l.deleteSelected},
			HSpacer{},
			PushButton{Text: "JSON Export", MinSize: Size{Width: 106, Height: 32}, OnClicked: l.exportJSON},
			PushButton{Text: "JSON Import", MinSize: Size{Width: 106, Height: 32}, OnClicked: l.importJSON},
		},
	}
}

func (l *LTakipApp) recordsTable() Widget {
	return TableView{
		AssignTo:         &l.table,
		AlternatingRowBG: true,
		ColumnsOrderable: true,
		StretchFactor:    1,
		Model:            l.model,
		Columns: []TableViewColumn{
			{Title: "Tur", Width: 110},
			{Title: "Tutar", Width: 140, Alignment: AlignFar},
			{Title: "Aciklama", Width: 520},
			{Title: "Tarih", Width: 130},
		},
		StyleCell: func(style *walk.CellStyle) {
			style.BackgroundColor = l.ui.row
			style.TextColor = l.ui.text
			if style.Row()%2 == 0 {
				style.BackgroundColor = l.ui.rowAlt
			}
			if style.Col() == 0 && style.Row() < len(l.model.records) {
				switch l.model.records[style.Row()].Type {
				case TypeIncome:
					style.TextColor = l.ui.success
				case TypeExpense:
					style.TextColor = l.ui.danger
				case TypeSalary:
					style.TextColor = l.ui.warning
				}
			}
		},
	}
}

func (l *LTakipApp) footer() Widget {
	return Composite{
		Background: SolidColorBrush{Color: l.ui.bg},
		Layout:     HBox{MarginsZero: true},
		Children: []Widget{
			Label{AssignTo: &l.statusLabel, Text: "Hazir", TextColor: l.ui.muted, StretchFactor: 1, EllipsisMode: EllipsisEnd},
			Label{Text: filepath.Base(l.dataPath), TextColor: l.ui.muted},
		},
	}
}

func (l *LTakipApp) showRecordDialog(recordType string) {
	var dlg *walk.Dialog
	var amountEdit, descEdit *walk.LineEdit
	var acceptPB, cancelPB *walk.PushButton

	_, err := Dialog{
		AssignTo:      &dlg,
		Title:         fmt.Sprintf("%s Ekle", typeLabel(recordType)),
		DefaultButton: &acceptPB,
		CancelButton:  &cancelPB,
		MinSize:       Size{Width: 390, Height: 190},
		Layout:        VBox{Margins: Margins{Left: 16, Top: 16, Right: 16, Bottom: 16}, Spacing: 10},
		Children: []Widget{
			Composite{
				Layout: Grid{Columns: 2, Spacing: 8},
				Children: []Widget{
					Label{Text: "Tutar"},
					LineEdit{AssignTo: &amountEdit, CueBanner: "Orn: 1000"},
					Label{Text: "Aciklama"},
					LineEdit{AssignTo: &descEdit, CueBanner: "Aciklama"},
				},
			},
			Composite{
				Layout: HBox{MarginsZero: true, Spacing: 8},
				Children: []Widget{
					HSpacer{},
					PushButton{
						AssignTo: &acceptPB,
						Text:     "Kaydet",
						OnClicked: func() {
							amount, err := parseAmount(amountEdit.Text())
							if err != nil || amount <= 0 {
								walk.MsgBox(dlg, "LTakip", "Lutfen gecerli bir tutar girin.", walk.MsgBoxIconWarning)
								return
							}

							description := strings.TrimSpace(descEdit.Text())
							if description == "" {
								description = typeLabel(recordType)
							}

							l.data.Records = append(l.data.Records, NewRecord(recordType, amount, description))
							if err := SaveData(l.dataPath, l.data); err != nil {
								walk.MsgBox(dlg, "LTakip", fmt.Sprintf("Kayit kaydedilemedi:\n%v", err), walk.MsgBoxIconError)
								return
							}
							l.refresh()
							l.setStatus("Kayit eklendi.")
							dlg.Accept()
						},
					},
					PushButton{AssignTo: &cancelPB, Text: "Vazgec", OnClicked: func() { dlg.Cancel() }},
				},
			},
		},
	}.Run(l.mainWindow)

	if err != nil {
		walk.MsgBox(l.mainWindow, "LTakip", fmt.Sprintf("Pencere acilamadi:\n%v", err), walk.MsgBoxIconError)
	}
}

func (l *LTakipApp) deleteSelected() {
	if l.table == nil {
		return
	}
	index := l.table.CurrentIndex()
	if index < 0 || index >= len(l.data.Records) {
		l.setStatus("Silmek icin listeden bir kayit secin.")
		return
	}

	if walk.MsgBox(l.mainWindow, "LTakip", "Secili kayit silinsin mi?", walk.MsgBoxYesNo|walk.MsgBoxIconQuestion) != walk.DlgCmdYes {
		return
	}

	l.data.Records = append(l.data.Records[:index], l.data.Records[index+1:]...)
	if err := SaveData(l.dataPath, l.data); err != nil {
		walk.MsgBox(l.mainWindow, "LTakip", fmt.Sprintf("Kayit silinemedi:\n%v", err), walk.MsgBoxIconError)
		return
	}
	l.refresh()
	l.setStatus("Secili kayit silindi.")
}

func (l *LTakipApp) themeButtonText() string {
	if l.config.DarkMode {
		return "Acik Mod"
	}
	return "Koyu Mod"
}

func (l *LTakipApp) toggleTheme() {
	l.config.DarkMode = !l.config.DarkMode
	if err := saveConfig(l.configPath, l.config); err != nil {
		walk.MsgBox(l.mainWindow, "LTakip", fmt.Sprintf("Tema kaydedilemedi:\n%v", err), walk.MsgBoxIconError)
		return
	}

	exe, err := os.Executable()
	if err != nil {
		walk.MsgBox(l.mainWindow, "LTakip", "Tema kaydedildi. Uygulamayi tekrar acinca uygulanacak.", walk.MsgBoxIconInformation)
		return
	}
	_, _ = os.StartProcess(exe, os.Args, &os.ProcAttr{Files: []*os.File{nil, nil, nil}})
	l.mainWindow.Close()
}

func (l *LTakipApp) exportJSON() {
	dlg := walk.FileDialog{
		Title:    "JSON disa aktar",
		FilePath: "ltakip-data.json",
		Filter:   "JSON Dosyasi (*.json)|*.json|Tum Dosyalar (*.*)|*.*",
	}
	ok, err := dlg.ShowSave(l.mainWindow)
	if err != nil {
		walk.MsgBox(l.mainWindow, "LTakip", fmt.Sprintf("Export penceresi acilamadi:\n%v", err), walk.MsgBoxIconError)
		return
	}
	if !ok {
		return
	}

	path := ensureJSONExt(dlg.FilePath)
	if err := ExportData(path, l.data); err != nil {
		walk.MsgBox(l.mainWindow, "LTakip", fmt.Sprintf("Export basarisiz:\n%v", err), walk.MsgBoxIconError)
		return
	}
	l.setStatus("JSON disa aktarildi: " + path)
}

func (l *LTakipApp) importJSON() {
	dlg := walk.FileDialog{
		Title:  "JSON ice aktar",
		Filter: "JSON Dosyasi (*.json)|*.json|Tum Dosyalar (*.*)|*.*",
	}
	ok, err := dlg.ShowOpen(l.mainWindow)
	if err != nil {
		walk.MsgBox(l.mainWindow, "LTakip", fmt.Sprintf("Import penceresi acilamadi:\n%v", err), walk.MsgBoxIconError)
		return
	}
	if !ok {
		return
	}

	imported, err := ImportData(dlg.FilePath)
	if err != nil {
		walk.MsgBox(l.mainWindow, "LTakip", fmt.Sprintf("Import basarisiz:\n%v", err), walk.MsgBoxIconError)
		return
	}
	l.data = imported
	if err := SaveData(l.dataPath, l.data); err != nil {
		walk.MsgBox(l.mainWindow, "LTakip", fmt.Sprintf("data.json guncellenemedi:\n%v", err), walk.MsgBoxIconError)
		return
	}
	l.refresh()
	l.setStatus("JSON ice aktarildi.")
}

func (l *LTakipApp) refresh() {
	totals := l.data.Totals()
	incomeCount, expenseCount, salaryCount := l.data.RecordCounts()
	l.incomeLabel.SetText(formatMoney(totals.Income))
	l.expenseLabel.SetText(formatMoney(totals.Expense))
	l.salaryLabel.SetText(formatMoney(totals.Salary))
	l.netLabel.SetText(formatMoney(totals.Net))
	l.countLabel.SetText(fmt.Sprintf("%d kayit", len(l.data.Records)))
	l.reportLabel.SetText(fmt.Sprintf("Gelir: %d kayit / Gider: %d kayit / Maas: %d kayit / Net: %s", incomeCount, expenseCount, salaryCount, formatMoney(totals.Net)))
	l.model.SetRecords(l.data.Records)
}

func (l *LTakipApp) setStatus(text string) {
	if l.statusLabel != nil {
		l.statusLabel.SetText(text)
	}
}

func parseAmount(input string) (float64, error) {
	normalized := strings.ReplaceAll(strings.TrimSpace(input), ",", ".")
	return strconv.ParseFloat(normalized, 64)
}

func formatMoney(value float64) string {
	return fmt.Sprintf("%.2f TL", value)
}

func ensureJSONExt(path string) string {
	if strings.EqualFold(filepath.Ext(path), ".json") {
		return path
	}
	return path + ".json"
}

func shorten(text string, max int) string {
	text = strings.TrimSpace(text)
	if max <= 0 || len([]rune(text)) <= max {
		return text
	}
	runes := []rune(text)
	return string(runes[:max-3]) + "..."
}

func loadConfig(path string) appConfig {
	var config appConfig
	content, err := os.ReadFile(path)
	if err != nil {
		return config
	}
	if err := json.Unmarshal(content, &config); err != nil {
		return appConfig{}
	}
	return config
}

func saveConfig(path string, config appConfig) error {
	content, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, content, 0644)
}
