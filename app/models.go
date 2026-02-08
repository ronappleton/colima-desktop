package app

type EngineKind string

const (
	EngineDocker EngineKind = "docker"
	EngineColima EngineKind = "colima"
)

type EngineInfo struct {
	ID          string     `json:"id"`
	Kind        EngineKind `json:"kind"`
	Active      bool       `json:"active"`
	Available   bool       `json:"available"`
	Description string     `json:"description"`
}

type ContainerInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Image   string `json:"image"`
	Status  string `json:"status"`
	Ports   string `json:"ports"`
	Created string `json:"created"`
}

type ContainerStat struct {
	ID      string `json:"id"`
	CPU     string `json:"cpu"`
	Mem     string `json:"mem"`
	MemPerc string `json:"memPerc"`
}

type ImageInfo struct {
	ID           string `json:"id"`
	Repository   string `json:"repository"`
	Tag          string `json:"tag"`
	Size         string `json:"size"`
	CreatedSince string `json:"createdSince"`
}

type VolumeInfo struct {
	Name       string `json:"name"`
	Driver     string `json:"driver"`
	Mountpoint string `json:"mountpoint"`
	CreatedAt  string `json:"createdAt"`
}

type EnvVar struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Settings struct {
	AutoStart        bool   `json:"autoStart"`
	PreferredEngine  string `json:"preferredEngine"`
	DashboardOnStart bool   `json:"dashboardOnStart"`
	ContainerSortKey string `json:"containerSortKey"`
	ContainerSortDir string `json:"containerSortDir"`
	ImageSortKey     string `json:"imageSortKey"`
	ImageSortDir     string `json:"imageSortDir"`
	VolumeSortKey    string `json:"volumeSortKey"`
	VolumeSortDir    string `json:"volumeSortDir"`
	ContainerFilter  string `json:"containerFilter"`
}
