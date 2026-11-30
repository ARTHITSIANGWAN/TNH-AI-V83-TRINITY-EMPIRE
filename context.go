package config

// ExecutionConnect - โครงสร้างตัวเชื่อม TNH Identity
type ExecutionConnect struct {
	Platform string `json:"platform"`
	Identity string `json:"identity"`
	Domain   string `json:"domain"`
}

// CurrentConnect - อัปเดตโครงสร้าง Cloudflare / Mobile Edge
var CurrentConnect = ExecutionConnect{
	Platform: "cloudflare_workers",
	Identity: "lowercase_minimal_style",
	Domain:   "arthitsiangwan.dev",
}
