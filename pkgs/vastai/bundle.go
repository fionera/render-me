package vastai

type Offer struct {
	IsBid              bool        `json:"is_bid"`
	InetUpBilled       interface{} `json:"inet_up_billed"`
	InetDownBilled     interface{} `json:"inet_down_billed"`
	External           bool        `json:"external"`
	Webpage            interface{} `json:"webpage"`
	Logo               string      `json:"logo"`
	Rentable           bool        `json:"rentable"`
	ComputeCap         int         `json:"compute_cap"`
	CreditBalance      float64     `json:"credit_balance"`
	CreditDiscount     float64     `json:"credit_discount"`
	CreditDiscountMax  float64     `json:"credit_discount_max"`
	DriverVersion      string      `json:"driver_version"`
	CudaMaxGood        float64     `json:"cuda_max_good"`
	MachineId          int         `json:"machine_id"`
	HostingType        interface{} `json:"hosting_type"`
	PublicIpaddr       string      `json:"public_ipaddr"`
	Geolocation        string      `json:"geolocation"`
	FlopsPerDphtotal   float64     `json:"flops_per_dphtotal"`
	DlperfPerDphtotal  float64     `json:"dlperf_per_dphtotal"`
	Reliability2       float64     `json:"reliability2"`
	HostRunTime        float64     `json:"host_run_time"`
	HostId             int         `json:"host_id"`
	Id                 int         `json:"id"`
	BundleId           int         `json:"bundle_id"`
	NumGpus            int         `json:"num_gpus"`
	TotalFlops         float64     `json:"total_flops"`
	MinBid             float64     `json:"min_bid"`
	DphBase            float64     `json:"dph_base"`
	DphTotal           float64     `json:"dph_total"`
	GpuName            string      `json:"gpu_name"`
	GpuRam             int         `json:"gpu_ram"`
	GpuDisplayActive   bool        `json:"gpu_display_active"`
	GpuMemBw           float64     `json:"gpu_mem_bw"`
	BwNvlink           float64     `json:"bw_nvlink"`
	DirectPortCount    int         `json:"direct_port_count"`
	GpuLanes           int         `json:"gpu_lanes"`
	PcieBw             float64     `json:"pcie_bw"`
	PciGen             float64     `json:"pci_gen"`
	Dlperf             float64     `json:"dlperf"`
	CpuName            string      `json:"cpu_name"`
	MoboName           string      `json:"mobo_name"`
	CpuRam             int         `json:"cpu_ram"`
	CpuCores           int         `json:"cpu_cores"`
	CpuCoresEffective  float64     `json:"cpu_cores_effective"`
	GpuFrac            float64     `json:"gpu_frac"`
	HasAvx             int         `json:"has_avx"`
	DiskSpace          float64     `json:"disk_space"`
	DiskName           string      `json:"disk_name"`
	DiskBw             float64     `json:"disk_bw"`
	InetUp             float64     `json:"inet_up"`
	InetDown           float64     `json:"inet_down"`
	StartDate          float64     `json:"start_date"`
	EndDate            float64     `json:"end_date"`
	Duration           float64     `json:"duration"`
	StorageCost        float64     `json:"storage_cost"`
	InetUpCost         float64     `json:"inet_up_cost"`
	InetDownCost       float64     `json:"inet_down_cost"`
	StorageTotalCost   float64     `json:"storage_total_cost"`
	Verification       string      `json:"verification"`
	StaticIp           bool        `json:"static_ip"`
	Score              float64     `json:"score"`
	DiscountRate       float64     `json:"discount_rate"`
	DiscountedHourly   float64     `json:"discounted_hourly"`
	DiscountedDphTotal float64     `json:"discounted_dph_total"`
	Rented             bool        `json:"rented"`
	BundledResults     int         `json:"bundled_results"`
	PendingCount       int         `json:"pending_count"`
}

type BundlesResponse struct {
	Offers []Offer `json:"offers"`
}

func FetchBundles() (*BundlesResponse, error) {
	var resp BundlesResponse
	if err := do("GET", "/bundles", nil, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}
