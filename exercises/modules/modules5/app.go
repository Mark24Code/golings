// Package app 汇总一周的分数。
package app

import "example.com/mathx"

// WeeklyAverage 计算七天每日分数的平均值。
func WeeklyAverage(days [7]float64) float64 {
	return mathx.Mean(days[:]...)
}
