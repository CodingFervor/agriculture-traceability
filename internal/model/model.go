package model

import "time"

type User struct {
	ID        int64     `json:"id" db:"id"`
	Username  string    `json:"username" db:"username"`
	Password  string    `json:"-" db:"password"`
	Name      string    `json:"name" db:"name"`
	Role      string    `json:"role" db:"role"` // admin, farm_owner, inspector, distributor
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Farm struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Code        string    `json:"code" db:"code"`
	Owner       string    `json:"owner" db:"owner"`
	Address     string    `json:"address" db:"address"`
	Region      string    `json:"region" db:"region"`
	Area        float64   `json:"area" db:"area"` // hectares
	Latitude    float64   `json:"latitude" db:"latitude"`
	Longitude   float64   `json:"longitude" db:"longitude"`
	Type        string    `json:"type" db:"type"` // crop, livestock, aquaculture
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Product struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Code        string    `json:"code" db:"code"`
	Category    string    `json:"category" db:"category"` // vegetable, fruit, grain, meat, dairy
	Origin      string    `json:"origin" db:"origin"`
	Unit        string    `json:"unit" db:"unit"`
	ShelfLife   int       `json:"shelf_life" db:"shelf_life"` // days
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Batch struct {
	ID            int64      `json:"id" db:"id"`
	BatchNo       string     `json:"batch_no" db:"batch_no"`
	ProductID     int64      `json:"product_id" db:"product_id"`
	FarmID        int64      `json:"farm_id" db:"farm_id"`
	Quantity      float64    `json:"quantity" db:"quantity"`
	Unit          string     `json:"unit" db:"unit"`
	ProductionDate time.Time `json:"production_date" db:"production_date"`
	ExpiryDate    time.Time  `json:"expiry_date" db:"expiry_date"`
	TraceCode     string     `json:"trace_code" db:"trace_code"`
	QRCodeURL     string     `json:"qrcode_url" db:"qrcode_url"`
	Status        string     `json:"status" db:"status"` // produced, processing, shipped, sold, recalled
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
}

type TraceRecord struct {
	ID          int64     `json:"id" db:"id"`
	BatchID     int64     `json:"batch_id" db:"batch_id"`
	Stage       string    `json:"stage" db:"stage"` // planting, harvesting, processing, packaging, shipping, retail
	Action      string    `json:"action" db:"action"`
	Location    string    `json:"location" db:"location"`
	OperatorID  int64     `json:"operator_id" db:"operator_id"`
	Images      string    `json:"images" db:"images"` // JSON array
	Notes       string    `json:"notes" db:"notes"`
	Timestamp   time.Time `json:"timestamp" db:"timestamp"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Inspection struct {
	ID           int64     `json:"id" db:"id"`
	BatchID      int64     `json:"batch_id" db:"batch_id"`
	InspectorID  int64     `json:"inspector_id" db:"inspector_id"`
	Type         string    `json:"type" db:"type"` // pesticide, heavy_metal, microbiology, quality
	Result       string    `json:"result" db:"result"` // passed, failed, pending
	Score        float64   `json:"score" db:"score"`
	ReportURL    string    `json:"report_url" db:"report_url"`
	Remarks      string    `json:"remarks" db:"remarks"`
	InspectedAt  time.Time `json:"inspected_at" db:"inspected_at"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type ColdChainLog struct {
	ID         int64     `json:"id" db:"id"`
	BatchID    int64     `json:"batch_id" db:"batch_id"`
	Temperature float64  `json:"temperature" db:"temperature"`
	Humidity   float64   `json:"humidity" db:"humidity"`
	Location   string    `json:"location" db:"location"`
	DeviceID   string    `json:"device_id" db:"device_id"`
	RecordedAt time.Time `json:"recorded_at" db:"recorded_at"`
}

type Certification struct {
	ID         int64      `json:"id" db:"id"`
	FarmID     int64      `json:"farm_id" db:"farm_id"`
	ProductID  *int64     `json:"product_id" db:"product_id"`
	Type       string     `json:"type" db:"type"` // organic, gap, green, pollution_free
	CertNo     string     `json:"cert_no" db:"cert_no"`
	Issuer     string     `json:"issuer" db:"issuer"`
	IssueDate  time.Time  `json:"issue_date" db:"issue_date"`
	ExpiryDate time.Time  `json:"expiry_date" db:"expiry_date"`
	Status     string     `json:"status" db:"status"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
}

type Recall struct {
	ID          int64     `json:"id" db:"id"`
	BatchID     int64     `json:"batch_id" db:"batch_id"`
	Reason      string    `json:"reason" db:"reason"`
	Level       string    `json:"level" db:"level"` // low, medium, high, critical
	Status      string    `json:"status" db:"status"` // initiated, in_progress, completed
	AffectedQty float64   `json:"affected_qty" db:"affected_qty"`
	Notes       string    `json:"notes" db:"notes"`
	InitiatedBy int64     `json:"initiated_by" db:"initiated_by"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type Supplier struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Code      string    `json:"code" db:"code"`
	Contact   string    `json:"contact" db:"contact"`
	Phone     string    `json:"phone" db:"phone"`
	Address   string    `json:"address" db:"address"`
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Distributor struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Code      string    `json:"code" db:"code"`
	Contact   string    `json:"contact" db:"contact"`
	Phone     string    `json:"phone" db:"phone"`
	Region    string    `json:"region" db:"region"`
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
