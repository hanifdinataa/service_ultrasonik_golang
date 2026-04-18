package model

import "iot-ultrasonik-server/config"

type UltraData struct {
	Distance float64 `json:"distance_cm"`
	Angle    int     `json:"servo_angle"`
}

func InsertUltra(d UltraData) error {
	_, err := config.DB.Exec(
		"INSERT INTO ultrasonic_data (distance_cm, servo_angle) VALUES (?, ?)",
		d.Distance, d.Angle)
	return err
}

func GetLatestUltra() (UltraData, error) {
	var u UltraData
	err := config.DB.QueryRow(
		"SELECT distance_cm, servo_angle FROM ultrasonic_data ORDER BY id DESC LIMIT 1").
		Scan(&u.Distance, &u.Angle)
	return u, err
}
