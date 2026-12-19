// modules6
// 从 v2 起，模块的主版本是它路径的一部分：go.mod 已经
// require 了 example.com/units/v2。导入路径也必须如此——里面的包名
// 仍然是普通的 units。

// I AM NOT DONE
package weather

import (
	"fmt"

	"example.com/units"
)

// Forecast 为美国受众渲染温度。
func Forecast(celsius float64) string {
	f, unit := units.CToF(celsius)
	return fmt.Sprintf("%.0f%s", f, unit)
}
