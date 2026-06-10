package main

import (
	"context"
	"fmt"
	"go-amap-v2/pkg/config"
	"go-amap-v2/pkg/utils"
	"go-amap-v2/service"
	"strconv"
	"sync"

	"github.com/cheggaaa/pb/v3"
	"golang.org/x/time/rate"
)

func main() {
	// 1. 加载配置文件
	config.LoadConfigYaml()
	// 2. 运行地理位置编码
	runGeocode("gd", "file\\苏州数据.xlsx", "苏州数据-coord.xlsx")
	// 3. 运行逆地理位置编码
	//runReGeocode("baidu", "C:\\Users\\ROOT\\Desktop\\NAME.xlsx", "NAME-coord.xlsx")

}

// 地理位置编码封装
func runGeocode(t string, in_file string, out_file string) {
	// 读取地址文件
	addres := utils.ReadExcel(in_file)

	num := len(addres)
	bar := pb.StartNew(num)
	fmt.Println("导入成功 数量:", num)

	var limiter *rate.Limiter

	var m service.MapService
	switch t {
	case "gd":
		// 创建地图服务
		m = &service.GdMap{}
		limiter = rate.NewLimiter(rate.Limit(config.Conf.Amap.Qps), 1)
	case "tx":
		m = &service.TxMap{}
		limiter = rate.NewLimiter(rate.Limit(config.Conf.Txmap.Qps), 1)
	case "baidu":

	}

	GeoInfos := make([]service.GeoCodeInfo, num) // 按顺序预分配

	var wg sync.WaitGroup

	for i, addr := range addres {

		wg.Go(func() {

			limiter.Wait(context.Background())

			info, err := m.Geocode(addr)
			if err == nil {
				GeoInfos[i] = *info // 放回对应位置，保持顺序
			}

			bar.Increment()
		})
	}

	wg.Wait()
	bar.Finish()

	utils.WriteExcel(GeoInfos, out_file)
}

// 逆地理位置编码
func runReGeocode(t string, in_file string, out_file string) {
	lat, lng := utils.ReadExcel2(in_file)
	num := len(lat)
	bar := pb.StartNew(num)
	fmt.Println("导入成功 数量:", num)
	var limiter *rate.Limiter
	var m service.MapService
	switch t {
	case "gd":
		break
	case "tx":
		break
	case "baidu":
		m = &service.BaiduMap{}
		limiter = rate.NewLimiter(rate.Limit(config.Conf.BaiduMap.Qps), 1)
	}
	GeoInfos := make([]service.GeoCodeInfo, num)

	var wg sync.WaitGroup
	for i, l := range lat {

		wg.Add(1)                       // 添加计数
		go func(i int, latStr string) { // 传入参数避免闭包问题
			defer wg.Done() // 执行完成后减计数

			limiter.Wait(context.Background())

			// 将字符串转换为float64
			latVal, err1 := strconv.ParseFloat(latStr, 64)
			lngVal, err2 := strconv.ParseFloat(lng[i], 64)

			if err1 != nil || err2 != nil {
				fmt.Printf("无法解析经纬度: 纬度=%s, 经度=%s\n", latStr, lng[i])
				bar.Increment()
				return
			}

			info, err := m.ReGeocode(latVal, lngVal)
			if err == nil {
				GeoInfos[i] = *info // 放回对应位置，保持顺序
			}

			bar.Increment()
		}(i, l) // 传入当前循环的值
	}

	wg.Wait() // 等待所有goroutine完成
	bar.Finish()

	utils.WriteExcel(GeoInfos, out_file) // 写入Excel文件
}
