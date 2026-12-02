package summary

import (
	"time"
)

type Summary struct {
	Title string
	//GenerationDate is automatically populated by the printer when creating the summary file
	GenerationDate            string
	MashingInfo               *MashingInfo
	LauternInfo               *LauternInfo
	HoppingInfo               *HoppingInfo
	CoolingInfo               *CoolingInfo
	PreFermentationInfos      []*PreFermentationInfo
	YeastInfo                 *YeastInfo
	BottlingInfo              *BottlingInfo
	MainFermentationInfo      *MainFermentationInfo
	SecondaryFermentationInfo *SecondaryFermentationInfo
	Statistics                *Statistics
	//Timeline is automatically populated by the printer when creating the summary file
	Timeline []string
}

type MashingInfo struct {
	MashingTemperature float32
	MashingNotes       string
	RastInfos          []*MashRastInfo
}

type MashRastInfo struct {
	Temperature float32 `json:"temperature,omitempty"`
	Time        float32 `json:"time,omitempty"`
	Notes       string  `json:"notes,omitempty"`
}

type LauternInfo struct {
	Notes    string
	Duration float32
	Amount   float32
}

type HoppingInfo struct {
	VolBeforeBoil *VolMeasurement
	HopInfos      []*HopInfo
	VolAfterBoil  *VolMeasurement
}

type VolMeasurement struct {
	Volume float32
	Notes  string
}

type HopInfo struct {
	Name     string  `json:"name,omitempty"`
	Grams    float32 `json:"grams,omitempty"`
	Alpha    float32 `json:"alpha,omitempty"`
	Time     float32 `json:"time,omitempty"`
	TimeUnit string  `json:"time_unit,omitempty"`
	Notes    string  `json:"notes,omitempty"`
}

type CoolingInfo struct {
	Temperature float32
	Time        float32
	Notes       string
}

type PreFermentationInfo struct {
	Volume float32
	SG     float32
	Notes  string
}

type YeastInfo struct {
	Temperature string //String to allow for ranges like 18-20
	Notes       string
}

type MainFermentationInfo struct {
	SGs        []*SGMeasurement
	Alcohol    float32
	DryHopInfo []*HopInfo
	EVG        float32
	Duration   float32
}

type SGMeasurement struct {
	SG    float32 `json:"sg,omitempty"`
	Date  string  `json:"date,omitempty"`
	Final bool    `json:"final,omitempty"`
	Notes string  `json:"notes,omitempty"`
}

type BottlingInfo struct {
	PreBottleVolume float32
	Carbonation     float32
	SugarAmount     float32
	SugarType       string
	Water           float32
	Temperature     float32
	Alcohol         float32
	VolumeBottled   float32
	Time            float32
	Notes           string
}

type SecondaryFermentationInfo struct {
	Days  int
	Notes string
}

type Statistics struct {
	Evaporation   float32
	Efficiency    float32
	FinishedTime  time.Time
	BrewingSystem string
}

func NewSummary() *Summary {
	return &Summary{}
}
