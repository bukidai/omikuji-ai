package model

type Omikuji struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ダミーのおみくじデータ
var allOmikuji = []Omikuji{
	{ID: 1, Name: "大吉", Description: "最高の一日になるでしょう！何事もうまくいく予感。"},
	{ID: 2, Name: "吉", Description: "良いことがありそうです。笑顔で過ごしましょう。"},
	{ID: 3, Name: "中吉", Description: "平穏で順調な一日です。普段通りの努力を。"},
	{ID: 4, Name: "小吉", Description: "ささやかな幸せが見つかるかも。見落とさないように。"},
	{ID: 5, Name: "末吉", Description: "今は耐える時。焦らず待てば吉となるでしょう。"},
	{ID: 6, Name: "凶", Description: "慎重に行動しましょう。周りへの感謝を忘れないで。"},
}

// GetAll はすべてのおみくじデータを返します
func GetAll() []Omikuji {
	return allOmikuji
}
