package models

import "time"

type User struct {
	IdUser    uint       `gorm:"primaryKey" json:"id_user"`
	Nama      string     `json:"nama"`
	Email     string     `gorm:"unique" json:"email"`
	Password  string     `json:"password"`
	Lahans    []Lahan    `gorm:"foreignKey:IdUser" json:"lahans"`
	Reminders []Reminder `gorm:"foreignKey:IdUser" json:"reminders"`
}

type Lahan struct {
	IdLahan          uint    `gorm:"primaryKey" json:"id_lahan"`
	IdUser           uint    `json:"id_user"`
	UkuranLahan      float64 `json:"ukuran_lahan"`
	IntensitasCahaya string  `gorm:"type:varchar(20)" json:"intensitas_cahaya"`
	Suhu             float64 `json:"suhu"`
	Kelembaban       float64 `json:"kelembaban"`
}

type Tanaman struct {
	IdTanaman       uint    `gorm:"primaryKey" json:"id_tanaman"`
	NamaTanaman     string  `json:"nama_tanaman"`
	KebutuhanCahaya string  `gorm:"type:varchar(20)" json:"kebutuhan_cahaya"`
	SuhuMin         float64 `json:"suhu_min"`
	SuhuMax         float64 `json:"suhu_max"`
	KelembabanMin   float64 `json:"kelembaban_min"`
	KelembabanMax   float64 `json:"kelembaban_max"`
	FrekuensiSiram  int     `json:"frekuensi_siram"`
}

type HasilOptimasi struct {
	IdHasilOptimasi uint    `gorm:"primaryKey" json:"id_hasil_optimasi"`
	IdLahan         uint    `json:"id_lahan"`
	IdTanaman       uint    `json:"id_tanaman"`
	SkorKecocokan   float64 `json:"skor_kecocokan"`
}

type Reminder struct {
	IdReminder    uint      `gorm:"primaryKey" json:"id_reminder"`
	IdUser        uint      `json:"id_user"`
	IdTanaman     uint      `json:"id_tanaman"`
	WaktuReminder time.Time `json:"waktu_reminder"`
	Frekuensi     string    `gorm:"type:varchar(20)" json:"frekuensi"`
}
