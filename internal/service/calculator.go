package service

func CalculatePointsFromOrder(amount float64) int {
	// 1 บาท = 1 point
	return int(amount)
}

func CalculatePointsFromTransaction(amount float64) int {
	// ตัวอย่าง rule: 1 บาท = 1 point
	return int(amount)
}

func CalculatePointsFromTrip(fare float64) int {
	// ตัวอย่าง rule: 1 trip = fare * 0.1 point หรือกำหนดตาม policy
	return int(fare * 0.1)
}
