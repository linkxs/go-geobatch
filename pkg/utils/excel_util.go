package utils

import (
	"fmt"
	"go-amap-v2/service"

	"github.com/xuri/excelize/v2"
)

/**
 * 读取excel表格
 */
func ReadExcel(filePath string) []string {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer f.Close()
	// Get value from cell by given worksheet name and cell reference.
	sheetName := f.GetSheetName(0)
	cols, err := f.GetCols(sheetName)
	if err != nil {
		return nil
	}

	if len(cols) == 0 {
		return nil
	}
	colA := cols[0][1:] // 第 1 列
	return colA
}

/** 读取excel第一列和第二列
 */
func ReadExcel2(filePath string) ([]string, []string) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		fmt.Println(err)
		return nil, nil
	}
	defer f.Close()
	// Get value from cell by given worksheet name and cell reference.
	sheetName := f.GetSheetName(0)
	cols, err := f.GetCols(sheetName)
	if err != nil {
		return nil, nil
	}
	if len(cols) == 0 {
		return nil, nil
	}
	colA := cols[0][1:]
	colB := []string{} // 初始化第二列
	if len(cols) >= 2 {
		colB = cols[1][1:] // 读取第二列，跳过标题行
	}
	return colA, colB
}

func WriteExcel(geoCodes []service.GeoCodeInfo, fileName string) {
	//3.生成excel表，导入数据
	sheetName := "Sheet1"
	f := excelize.NewFile()
	defer f.Close()
	// 写入表头
	headers := []string{"地址", "省份", "城市", "区县", "街道", "经纬度", "经度", "纬度"}
	for i, v := range headers {
		colName, _ := excelize.ColumnNumberToName(i + 1)
		cellName := colName + "1"
		f.SetCellValue(sheetName, cellName, v)
	}
	setHandlerStyle(f)
	// 写入数据
	for i, v := range geoCodes {
		rowNum := i + 2 // 从第2行开始写入数据，因为第一行是表头

		// 指定要导出的字段及顺序
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", rowNum), v.Address)  // 地址
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", rowNum), v.Province) // 省份
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", rowNum), v.City)     // 城市
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", rowNum), v.District) // 区县
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", rowNum), v.Street)   // 街道
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", rowNum), v.Location) // 经纬度
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", rowNum), v.Lng)      // 经度
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", rowNum), v.Lat)      // 纬度

	}
	// 根据指定路径保存文件
	if err := f.SaveAs(fileName); err != nil {
		fmt.Println(err)
	}
}

// 设置单元格样式

func setHandlerStyle(f *excelize.File) {
	font := &excelize.Font{
		Color: "FFFFFF", // 白色字体
		Bold:  true,     // 加粗
	}
	alignment := &excelize.Alignment{
		Horizontal: "center", // 水平居中
		Vertical:   "center", // 垂直居中
	}

	style1, err := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"ED7D31"}, // 背景
			Pattern: 1,
		},
		Font:      font,
		Alignment: alignment,
	})
	if err != nil {
		fmt.Println(err)
	}

	style2, err := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"5B9BD5"}, // 背景
			Pattern: 1,
		},
		Font:      font,
		Alignment: alignment,
	})
	if err != nil {
		fmt.Println(err)
	}

	f.SetCellStyle("Sheet1", "A1", "A1", style1)
	f.SetCellStyle("Sheet1", "B1", "H1", style2)

	// 设置列宽
	f.SetColWidth("Sheet1", "A", "A", 50) // 将A列宽度设置为20
	f.SetColWidth("Sheet1", "B", "E", 10) // 将A列宽度设置为20
	f.SetColWidth("Sheet1", "F", "H", 20) // 将A列宽度设置为20
}
