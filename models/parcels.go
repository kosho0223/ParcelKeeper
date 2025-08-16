package models

type Parcel struct {
	ID         uint   `gorm:"primaryKey" json:"id"` // 主キー
	Name       string `json:"name"`	// 受取人名
	Sender     string `json:"sender"`		//差し出し人名
	ArrivalAt  string `json:"arrival_at"`		// 到着日時
	PickedUpAt string `json:"picked_up_at"`	// 受取日時
	Status     bool   `json:"status"`	// 受取ステータス（true: 受取済み, false: 未受取）
}
