package tool

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/fatih/color"
	"github.com/iancoleman/orderedmap"
	"github.com/tealeg/xlsx"
	"github.com/xuri/excelize/v2"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type Cfg struct {
	SourcePath string   `json:"sourcePath"`
	BinPath    string   `json:"binPath"`
	Paths      []string `json:"paths"`
	Paths2     []string `json:"paths2"`
}
type zTask struct {
	path string
	name string
}

var taskList []zTask
var GameConfig = orderedmap.New()

func ExcelToJson() {
	color.Red("配表千万行,安全第一行~")
	color.Red("配表不心细,程序泪两行~")

	// os.Args 包含命令本身的名称和传递给它的参数
	args := os.Args
	cfgpath := "./cfg.json"
	cfgName := "gameConfig.json"
	var addpath string
	// 第一个参数是程序名称，所以实际的参数从索引 1 开始
	for i, arg := range args {
		color.Red("Argument %d: %s\n", i, arg)
		switch i {
		case 1:
			cfgpath = arg
			break
		case 2:
			addpath = arg
			break
		case 3:
			cfgName = arg
			break
		}

	}

	// 读取JSON文件内容
	data, err := os.ReadFile(cfgpath)
	if err != nil {
		color.Red("无法读取文件：%v", err)
	}

	// 解析JSON数据
	var cfg Cfg
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		color.Red("无法解析JSON数据：%v", err)
	}

	// 定义文件夹路径
	dirPath := cfg.SourcePath
	gameConfig := orderedmap.New()
	if addpath != "" {
		color.Red("进入补充打表模式 %s\n", addpath)
		dirPath = addpath
		jsonData, err := os.ReadFile(cfg.BinPath + "gameConfig.json")
		if err != nil {
			color.Red("无法读取文件：%v", err)
		}
		err = json.Unmarshal([]byte(jsonData), &gameConfig)
		if err != nil {
			log.Fatalf("Error occurred during unmarshaling. Error: %s", err.Error())
		}

	}

	ch := make(chan *orderedmap.OrderedMap)
	log_ch := make(chan string)

	// 遍历文件夹中的所有文件
	//count := 0
	err = filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		// 如果文件不是 Excel 文件，则跳过
		if !isExcelFile(info.Name()) {
			return nil
		}

		taskList = append(taskList, zTask{
			path: path,
			name: info.Name(),
		})
		//go LoadExcel(path, info.Name(), ch, log_ch, &wg)
		return nil
	})

	if err != nil {
		fmt.Println(err)
	}

	go func() {
		for data := range log_ch {

			fmt.Println(data)
		}
	}()

	r_ct := 12
	ct := 12
	taskCount := len(taskList)
	if ct > taskCount {
		ct = taskCount
		r_ct = taskCount
	}
	for i := 0; i < ct; i++ {
		var task = taskList[i]
		go LoadExcel2(task.path, task.name, ch, log_ch)
	}
	for data := range ch {
		for _, key := range data.Keys() {
			//fmt.Printf("Received data: %v\n", )
			//color.Green(key)
			chanData, _ := data.Get(key)
			gameConfig.Set(key, chanData)
			dealJson(key, chanData)
		}
		//单表结束时机
		ct++
		if ct >= taskCount+r_ct {
			close(ch)
			close(log_ch)
		} else if ct <= taskCount {
			var task = taskList[ct-1]
			go LoadExcel2(task.path, task.name, ch, log_ch)
		}

	}

	//导出json
	jsonData, err := json.Marshal(gameConfig)
	content := string(jsonData)
	content = strings.ReplaceAll(content, "\\u003c", "<") // 必须是两个斜杆，不能改成一个斜杆
	content = strings.ReplaceAll(content, "\\u003e", ">")
	content = strings.ReplaceAll(content, "\\u0026", "&")
	if err != nil {
		fmt.Println("JSON marshal error:", err)
		return
	}
	saveFile(cfg.BinPath, content, cfgName)
	if addpath != "" {
		color.Green("本次【补充打表】打表顺利完成=======")
		color.Green("本次【补充打表】打表顺利完成=======")
		color.Green("本次【补充打表】打表顺利完成=======")
		return
	}
	// 遍历有序的 map
	for _, key := range gameConfig.Keys() {
		value, _ := gameConfig.Get(key)
		jsonData2, _ := json.Marshal(value)
		// 格式化 JSON 数据
		var formattedData bytes.Buffer
		json.Indent(&formattedData, jsonData2, "", "  ")

		content := string(jsonData2)
		content = strings.ReplaceAll(content, "\\u003c", "<") // 必须是两个斜杆，不能改成一个斜杆
		content = strings.ReplaceAll(content, "\\u003e", ">")
		content = strings.ReplaceAll(content, "\\u0026", "&")
		saveFile(cfg.BinPath+"jsons/", content, key+".json")

		//content2 := formattedData.String()
		//content2 = strings.ReplaceAll(content2, "\\u003c", "<") // 必须是两个斜杆，不能改成一个斜杆
		//content2 = strings.ReplaceAll(content2, "\\u003e", ">")
		//content2 = strings.ReplaceAll(content2, "\\u0026", "&")
		//saveFile(cfg.BinPath+"jsons_fy/", content2, key+".json")
	}
	for _, path1 := range cfg.Paths {
		_, err := os.Stat(path1)
		if err != nil {
			continue
		}
		err = CopyFile(cfg.BinPath+cfgName, path1+cfgName)
		if err != nil {
			return
		}
	}

	for _, path2 := range cfg.Paths2 {
		_, err := os.Stat(path2)
		if err != nil {
			continue
		}
		err = CopyDir(cfg.BinPath+"jsons/", path2)
		if err != nil {
			return
		}
	}
	color.Green("本次打表顺利完成/----S-U-C-/")
	color.Green("本次打表顺利完成/----S-U-C-/")
	color.Green("本次打表顺利完成/----S-U-C-/")
}
func saveFile(path string, content string, name string) {
	_, err := os.Stat(path)

	if err == nil {
		err := os.WriteFile(path+name, []byte(content), 0644)
		if err != nil {
			fmt.Println("Write file error:", err)
			return
		}
	}

}

// 复制文件夹及其内容
func CopyDir(sourceDir, destinationDir string) error {
	// 创建目标文件夹
	err := os.MkdirAll(destinationDir, 0755)
	if err != nil {
		return err
	}

	// 遍历源文件夹
	fileInfos, err := os.ReadDir(sourceDir)
	if err != nil {
		return err
	}

	for _, fileInfo := range fileInfos {
		sourcePath := filepath.Join(sourceDir, fileInfo.Name())
		destinationPath := filepath.Join(destinationDir, fileInfo.Name())

		if fileInfo.IsDir() {
			// 如果是子文件夹，则递归复制子文件夹
			err = CopyDir(sourcePath, destinationPath)
			if err != nil {
				return err
			}
		} else {
			// 如果是文件，则复制文件
			err = CopyFile(sourcePath, destinationPath)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// 复制文件
func CopyFile(sourcePath, destinationPath string) error {
	// 打开源文件
	srcFile, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer func(srcFile *os.File) {
		err := srcFile.Close()
		if err != nil {

		}
	}(srcFile)

	// 创建目标文件
	dstFile, err := os.Create(destinationPath)
	if err != nil {
		return err
	}
	defer func(dstFile *os.File) {
		err := dstFile.Close()
		if err != nil {

		}
	}(dstFile)

	// 复制文件内容
	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return err
	}

	return nil
}

// 序列化
func marshal_inner(data interface{}) ([]byte, error) {
	bf := bytes.NewBuffer([]byte{})
	jsonEncoder := json.NewEncoder(bf)
	jsonEncoder.SetEscapeHTML(false)
	if err := jsonEncoder.Encode(data); err != nil {
		return nil, err
	}

	return bf.Bytes(), nil
}

// 判断文件是否为 Excel 文件
func isExcelFile(filename string) bool {
	ext := filepath.Ext(filename)
	if strings.HasPrefix(filename, "~") {
		return false
	}
	return ext == ".xlsx" || ext == ".xls" || ext == ".xlsm" || ext == ".xlsb"
}

var errStr = []string{"#VALUE!", "#REF!", "#DIV/0!", "#NUM!", "#NULL!", "#NAME?", "#N/A", "#CALC!"}

func checkErrStr(str string) bool {
	// 判断matchStr是否在result中
	isExist := false
	for _, v := range errStr {
		if v == str {
			isExist = true
			break
		}
	}
	return isExist
}
func LoadExcel2(path, name string, ch chan *orderedmap.OrderedMap, log_ch chan string) any {
	//读取完了就发过去
	gameConfig := orderedmap.New()
	// 打开 Excel 文件
	xlFile, err := xlsx.OpenFile(path)
	if err != nil {
		fmt.Println(err)
		return gameConfig
	}

	// 遍历工作表和行，输出单元格的值
	for _, sheet := range xlFile.Sheets {
		if len(sheet.Rows) <= 3 {
			continue
		}
		if len(sheet.Rows[0].Cells) <= 0 {
			continue
		}

		needRun := sheet.Rows[0].Cells[0].Value
		if needRun != "needRun" {
			continue
		}
		if len(sheet.Rows[0].Cells) <= 1 {
			continue
		}
		table_name := sheet.Rows[0].Cells[1].Value
		log_ch <- color.GreenString("executing... %s %s 行数:%d列数: %d ", name, table_name, len(sheet.Rows), len(sheet.Rows[0].Cells))
		dataList := make([]interface{}, 0)
		// 创建一个空的切片
		var keys = make(map[string]string)
		var value_types = make(map[string]string)

		idMap := make(map[int]bool)
		noId := true
		for hang, row := range sheet.Rows {
			if hang == 0 || hang == 1 {
				continue
			}
			// 创建一个空的 map
			data := orderedmap.New()
			hasValue := false
			for lie, cell := range row.Cells {
				if hang == 2 {
					//keys = append(keys, cell.Value)
					keys[strconv.Itoa(lie)] = cell.Value
					if cell.Value == "id" {
						noId = false
					}
					continue
				} else if hang == 3 {
					//value_types = append(value_types, cell.Value)
					value_types[strconv.Itoa(lie)] = cell.Value
					continue
				} else {
					key := keys[strconv.Itoa(lie)]
					if cell.Value == "" && key == "id" {
						break
					}
					if cell.Value == "" {
						continue
					}
					if len(keys) <= lie {
						continue
					}

					value_type := value_types[strconv.Itoa(lie)]
					//fmt.Println(hang, lie)
					//fmt.Println(cell.Value)
					if value_type == "" {
						continue
					}
					if checkErrStr(cell.Value) {
						log_ch <- color.RedString("出错误了 出错误了 公式报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, lie, cell.Value)
						log_ch <- color.RedString("出错误了 出错误了 公式报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, lie, cell.Value)
						log_ch <- color.RedString("出错误了 出错误了 公式报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, lie, cell.Value)
						log_ch <- color.RedString("出错误了 出错误了 公式报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, lie, cell.Value)
						log_ch <- color.RedString("出错误了 出错误了 公式报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, lie, cell.Value)
						log_ch <- color.RedString("出错误了 出错误了 公式报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, lie, cell.Value)
						panic(fmt.Sprintf("出错误了 出错误了 公式没了%s", cell.Value))
					}
					var value, err1 any
					switch value_type {
					case "boolean":
						if cell.Value == "true" {
							//data[keys[lie]] = true
							data.Set(key, true)
						} else {
							//data[keys[lie]] = false
							data.Set(key, false)
						}

						break
					case "int":
						pattern := regexp.MustCompile(`[.E]`)
						containsDot := pattern.MatchString(cell.Value)
						if containsDot {
							value, err1 = strconv.ParseFloat(cell.Value, 64)
							data.Set(key, value)
						} else {
							value, err1 = strconv.Atoi(cell.Value)
							data.Set(key, value)
						}
						break
					case "number":
						containsDot := strings.Contains(cell.Value, ".")
						if containsDot {
							value, err1 = strconv.ParseFloat(cell.Value, 64)
							data.Set(key, value)
						} else {
							value, err1 = strconv.Atoi(cell.Value)
							data.Set(key, value)
						}
						break
					case "float":
						value, err1 = strconv.ParseFloat(cell.Value, 64)
						data.Set(key, value)
						break
					case "json":
						//value := strings.Replace(cell.Value, "\\n", "\n", -1)
						cell_value := orderedmap.New()
						cell_value.UnmarshalJSON([]byte(cell.Value))
						data.Set(key, cell_value)
						break

					case "string":
						//data[keys[lie]] = cell.Value
						value := strings.Replace(cell.Value, "\\n", "\n", -1)
						data.Set(key, value)
					}
					if err1 != nil {
						log_ch <- color.RedString("出错误了 报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, lie, cell.Value)
						log_ch <- color.RedString("出错误了 报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, len(sheet.Rows[0].Cells), cell.Value)
						log_ch <- color.RedString("出错误了报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, len(sheet.Rows[0].Cells), cell.Value)
						panic(err1)
					}
					hasValue = true
				}

			}

			//	push 数据
			if hasValue {
				id, exists := data.Get("id")
				if exists {
					id2 := id.(int)
					hasId, _ := idMap[id2]
					if hasId {
						log_ch <- color.RedString("ERR  %s %s id 重复!! %d", name, table_name, id)
					}
					idMap[id2] = true
				}
				//fmt.Println("Map:", idMap)
				dataList = append(dataList, data)
			}
		}
		if noId {
			log_ch <- color.BlueString("executing... %s %s id 字段 不存在", name, table_name)

		}
		//gameConfig[table_name] = data_list
		GameConfig.Set(table_name, dataList)
		gameConfig.Set(table_name, dataList)
	}
	ch <- gameConfig
	return gameConfig
}
func LoadExcel(path, name string, ch chan *orderedmap.OrderedMap, log_ch chan string) any {
	//读取完了就发过去
	gameConfig := orderedmap.New()
	// 打开 Excel 文件
	//xlFile, err := xlsx.OpenFile(path)
	xlFile, err := excelize.OpenFile(path, excelize.Options{})

	if err != nil {
		fmt.Println(err)
		log_ch <- color.RedString("加载excel err... %s ", err)
		return gameConfig
	}

	for i := 0; i < xlFile.SheetCount; i++ {
		sheet := xlFile.GetSheetName(i)
		println(sheet)
		//
		//if err != nil {
		//	log.Fatal(err)
		//}
		//
		//if len(sheet.Rows) <= 3 {
		//	continue
		//}
		//if len(sheet.Rows[0].Cells) <= 0 {
		//	continue
		//}
		//
		//needRun := sheet.Rows[0].Cells[0].Value
		//if needRun.String() != "needRun" {
		//	continue
		//}
		//if len(sheet.Rows[0].Cells) <= 1 {
		//	continue
		//}
		//table_name := sheet.Rows[0].Cells[1].Value
		//log_ch <- color.GreenString("executing... %s %s 行数:%d列数: %d ", name, table_name, len(sheet.Rows), len(sheet.Rows[0].Cells))
		//dataList := make([]interface{}, 0)
		//// 创建一个空的切片
		//var keys = make(map[string]string)
		//var value_types = make(map[string]string)
		//
		//idMap := make(map[int]bool)
		//noId := true
		//for hang, row := range sheet.Rows {
		//	if hang == 0 || hang == 1 {
		//		continue
		//	}
		//	// 创建一个空的 map
		//	data := orderedmap.New()
		//	hasValue := false
		//	for lie, cell := range row.Cells {
		//		if hang == 2 {
		//			//keys = append(keys, cell.Value)
		//			keys[strconv.Itoa(lie)] = cell.Value.String()
		//			if cell.Value.String() == "id" {
		//				noId = false
		//			}
		//			continue
		//		} else if hang == 3 {
		//			//value_types = append(value_types, cell.Value)
		//			value_types[strconv.Itoa(lie)] = cell.Value.String()
		//			continue
		//		} else {
		//			key := keys[strconv.Itoa(lie)]
		//			if cell.Value.String() == "" && key == "id" {
		//				break
		//			}
		//			if cell.Value.String() == "" {
		//				continue
		//			}
		//			if len(keys) <= lie {
		//				continue
		//			}
		//
		//			value_type := value_types[strconv.Itoa(lie)]
		//			//fmt.Println(hang, lie)
		//			//fmt.Println(cell.Value)
		//			if value_type == "" {
		//				continue
		//			}
		//			if checkErrStr(cell.Value.String()) {
		//				log_ch <- color.RedString("出错误了 出错误了 公式报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, lie, cell.Value)
		//				log_ch <- color.RedString("出错误了 出错误了 公式报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, lie, cell.Value)
		//				log_ch <- color.RedString("出错误了 出错误了 公式报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, lie, cell.Value)
		//				log_ch <- color.RedString("出错误了 出错误了 公式报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, lie, cell.Value)
		//				log_ch <- color.RedString("出错误了 出错误了 公式报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, lie, cell.Value)
		//				log_ch <- color.RedString("出错误了 出错误了 公式报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, lie, cell.Value)
		//				panic(fmt.Sprintf("出错误了 出错误了 公式没了%s", cell.Value))
		//			}
		//			var value, err1 any
		//			switch value_type {
		//			case "boolean":
		//				if cell.Value.String() == "true" {
		//					//data[keys[lie]] = true
		//					data.Set(key, true)
		//				} else {
		//					//data[keys[lie]] = false
		//					data.Set(key, false)
		//				}
		//
		//				break
		//			case "int":
		//				pattern := regexp.MustCompile(`[.E]`)
		//				containsDot := pattern.MatchString(cell.Value.String())
		//				if containsDot {
		//					value, err1 = strconv.ParseFloat(cell.Value.String(), 64)
		//					data.Set(key, value)
		//				} else {
		//					value, err1 = strconv.Atoi(cell.Value.String())
		//					data.Set(key, value)
		//				}
		//				break
		//			case "number":
		//				containsDot := strings.Contains(cell.Value.String(), ".")
		//				if containsDot {
		//					value, err1 = strconv.ParseFloat(cell.Value.String(), 64)
		//					data.Set(key, value)
		//				} else {
		//					value, err1 = strconv.Atoi(cell.Value.String())
		//					data.Set(key, value)
		//				}
		//				break
		//			case "float":
		//				value, err1 = strconv.ParseFloat(cell.Value.String(), 64)
		//				data.Set(key, value)
		//				break
		//			case "json":
		//				//value := strings.Replace(cell.Value, "\\n", "\n", -1)
		//				cell_value := orderedmap.New()
		//				cell_value.UnmarshalJSON([]byte(cell.Value.String()))
		//				data.Set(key, cell_value)
		//				break
		//
		//			case "string":
		//				//data[keys[lie]] = cell.Value
		//				value := strings.Replace(cell.Value.String(), "\\n", "\n", -1)
		//				data.Set(key, value)
		//			}
		//			if err1 != nil {
		//				log_ch <- color.RedString("出错误了 报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, lie, cell.Value)
		//				log_ch <- color.RedString("出错误了 报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, len(sheet.Rows[0].Cells), cell.Value)
		//				log_ch <- color.RedString("出错误了报错... %s %s 行数:%d列数: %d %s", name, table_name, hang, len(sheet.Rows[0].Cells), cell.Value)
		//				panic(err1)
		//			}
		//			hasValue = true
		//		}
		//
		//	}
		//
		//	//	push 数据
		//	if hasValue {
		//		id, exists := data.Get("id")
		//		if exists {
		//			id2 := id.(int)
		//			hasId, _ := idMap[id2]
		//			if hasId {
		//				log_ch <- color.RedString("ERR  %s %s id 重复!! %d", name, table_name, id)
		//			}
		//			idMap[id2] = true
		//		}
		//		//fmt.Println("Map:", idMap)
		//		dataList = append(dataList, data)
		//	}
		//}
		//if noId {
		//	log_ch <- color.BlueString("executing... %s %s id 字段 不存在", name, table_name)
		//
		//}
		////gameConfig[table_name] = data_list
		//GameConfig.Set(table_name.String(), dataList)
		//gameConfig.Set(table_name.String(), dataList)
	}

	ch <- gameConfig
	return gameConfig
}
