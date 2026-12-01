package domain

type DNSCheck struct {
	Record   string `json:"record"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Expected string `json:"expected"`
	Found    string `json:"found"`
	Ok       bool   `json:"ok"`
}
