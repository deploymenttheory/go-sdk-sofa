package models

import (
	"time"
)

type TVOSV2FeedResponse struct {
	BackgroundSecurityImprovements struct{} `json:"BackgroundSecurityImprovements"`
	CveDetails                     struct {
		Cve202514174 struct {
			Apple struct {
				ExploitedStatement string `json:"ExploitedStatement"`
			} `json:"Apple"`
			Exploited        bool     `json:"Exploited"`
			ExploitedSources []string `json:"ExploitedSources"`
			Kev              struct {
				DateAdded                  string `json:"DateAdded"`
				DueDate                    string `json:"DueDate"`
				KnownRansomwareCampaignUse string `json:"KnownRansomwareCampaignUse"`
				Product                    string `json:"Product"`
				VendorProject              string `json:"VendorProject"`
			} `json:"KEV"`
		} `json:"CVE-2025-14174"`
		Cve202543510 struct {
			Exploited        bool     `json:"Exploited"`
			ExploitedSources []string `json:"ExploitedSources"`
			Kev              struct {
				DateAdded                  string `json:"DateAdded"`
				DueDate                    string `json:"DueDate"`
				KnownRansomwareCampaignUse string `json:"KnownRansomwareCampaignUse"`
				Product                    string `json:"Product"`
				VendorProject              string `json:"VendorProject"`
			} `json:"KEV"`
		} `json:"CVE-2025-43510"`
		Cve202543520 struct {
			Exploited        bool     `json:"Exploited"`
			ExploitedSources []string `json:"ExploitedSources"`
			Kev              struct {
				DateAdded                  string `json:"DateAdded"`
				DueDate                    string `json:"DueDate"`
				KnownRansomwareCampaignUse string `json:"KnownRansomwareCampaignUse"`
				Product                    string `json:"Product"`
				VendorProject              string `json:"VendorProject"`
			} `json:"KEV"`
		} `json:"CVE-2025-43520"`
		Cve202543529 struct {
			Apple struct {
				ExploitedStatement string `json:"ExploitedStatement"`
			} `json:"Apple"`
			Exploited        bool     `json:"Exploited"`
			ExploitedSources []string `json:"ExploitedSources"`
			Kev              struct {
				DateAdded                  string `json:"DateAdded"`
				DueDate                    string `json:"DueDate"`
				KnownRansomwareCampaignUse string `json:"KnownRansomwareCampaignUse"`
				Product                    string `json:"Product"`
				VendorProject              string `json:"VendorProject"`
			} `json:"KEV"`
		} `json:"CVE-2025-43529"`
		Cve2026111497 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited        bool     `json:"Exploited"`
			ExploitedSources []string `json:"ExploitedSources"`
			Kev              struct {
				DateAdded                  string `json:"DateAdded"`
				DueDate                    string `json:"DueDate"`
				KnownRansomwareCampaignUse string `json:"KnownRansomwareCampaignUse"`
				Product                    string `json:"Product"`
				VendorProject              string `json:"VendorProject"`
			} `json:"KEV"`
		} `json:"CVE-2026-111497"`
		Cve2026112411 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112411"`
		Cve2026112416 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112416"`
		Cve2026112419 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112419"`
		Cve2026112425 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112425"`
		Cve2026112432 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112432"`
		Cve2026112435 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112435"`
		Cve2026112446 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112446"`
		Cve2026112450 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112450"`
		Cve2026112454 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112454"`
		Cve2026112455 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112455"`
		Cve2026112459 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112459"`
		Cve2026112463 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112463"`
		Cve2026112464 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112464"`
		Cve2026112465 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112465"`
		Cve2026112466 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112466"`
		Cve2026112468 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112468"`
		Cve2026112469 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112469"`
		Cve2026112470 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112470"`
		Cve2026112474 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112474"`
		Cve2026112476 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112476"`
		Cve2026112477 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112477"`
		Cve2026112485 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112485"`
		Cve2026112490 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112490"`
		Cve2026112491 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112491"`
		Cve2026112501 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112501"`
		Cve2026112514 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112514"`
		Cve2026112515 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112515"`
		Cve2026112516 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112516"`
		Cve2026112517 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112517"`
		Cve2026112518 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112518"`
		Cve2026112527 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112527"`
		Cve2026112546 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112546"`
		Cve2026112560 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112560"`
		Cve2026112561 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112561"`
		Cve2026112563 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112563"`
		Cve2026112566 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112566"`
		Cve2026112567 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112567"`
		Cve2026112571 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112571"`
		Cve2026112576 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112576"`
		Cve2026112595 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112595"`
		Cve2026112596 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112596"`
		Cve2026112599 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112599"`
		Cve2026112606 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112606"`
		Cve2026112608 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112608"`
		Cve2026112615 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112615"`
		Cve2026112620 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112620"`
		Cve2026112626 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112626"`
		Cve2026112637 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112637"`
		Cve2026112638 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112638"`
		Cve2026112640 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112640"`
		Cve2026112642 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112642"`
		Cve2026112655 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112655"`
		Cve2026112656 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112656"`
		Cve2026112657 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112657"`
		Cve2026112664 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112664"`
		Cve2026112665 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112665"`
		Cve2026112666 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112666"`
		Cve2026112669 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112669"`
		Cve2026112679 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112679"`
		Cve2026112684 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112684"`
		Cve2026112685 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112685"`
		Cve2026112686 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112686"`
		Cve2026112687 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112687"`
		Cve2026112689 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112689"`
		Cve2026112692 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112692"`
		Cve2026112694 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112694"`
		Cve2026112697 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112697"`
		Cve2026112705 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112705"`
		Cve2026112706 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112706"`
		Cve2026113882 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113882"`
		Cve2026113898 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113898"`
		Cve2026113904 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113904"`
		Cve2026113907 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113907"`
		Cve2026113910 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113910"`
		Cve2026113912 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113912"`
		Cve2026113915 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113915"`
		Cve2026113920 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113920"`
		Cve2026113926 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113926"`
		Cve2026113927 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113927"`
		Cve2026113928 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113928"`
		Cve2026113931 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113931"`
		Cve2026113950 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113950"`
		Cve2026113953 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113953"`
		Cve2026113963 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113963"`
		Cve2026113964 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113964"`
		Cve2026113965 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113965"`
		Cve2026113968 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113968"`
		Cve2026113969 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113969"`
		Cve2026113970 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113970"`
		Cve2026113973 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113973"`
		Cve2026113975 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113975"`
		Cve2026113977 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113977"`
		Cve2026113987 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113987"`
		Cve2026114001 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114001"`
		Cve2026114025 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114025"`
		Cve2026114026 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114026"`
		Cve2026132305 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132305"`
		Cve2026132313 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132313"`
		Cve2026132314 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132314"`
		Cve2026132330 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132330"`
		Cve2026132349 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132349"`
		Cve2026132350 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132350"`
		Cve2026132369 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132369"`
		Cve2026132386 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132386"`
		Cve2026132400 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132400"`
		Cve2026132401 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132401"`
		Cve2026132402 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132402"`
		Cve2026132403 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132403"`
		Cve2026132408 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132408"`
		Cve2026132409 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132409"`
		Cve2026132416 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132416"`
		Cve2026132418 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132418"`
		Cve2026132427 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132427"`
		Cve2026132434 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132434"`
		Cve2026132439 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132439"`
		Cve2026132441 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132441"`
		Cve2026132442 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132442"`
		Cve2026132445 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132445"`
		Cve2026132447 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132447"`
		Cve2026132463 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132463"`
		Cve2026132465 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132465"`
		Cve2026132467 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132467"`
		Cve2026132470 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132470"`
		Cve2026132483 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132483"`
		Cve2026132485 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132485"`
		Cve2026132490 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132490"`
		Cve2026132500 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132500"`
		Cve2026132505 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132505"`
		Cve2026132509 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132509"`
		Cve2026132511 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132511"`
		Cve2026132512 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132512"`
		Cve2026132515 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132515"`
		Cve2026132521 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132521"`
		Cve2026132524 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132524"`
		Cve2026132526 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132526"`
		Cve2026132530 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132530"`
		Cve2026132531 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132531"`
		Cve2026132534 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132534"`
		Cve2026132537 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132537"`
		Cve2026132546 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132546"`
		Cve2026132549 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132549"`
		Cve2026132552 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132552"`
		Cve2026132553 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132553"`
		Cve2026132555 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132555"`
		Cve2026132557 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132557"`
		Cve2026145386 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145386"`
		Cve2026145396 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145396"`
		Cve2026145398 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145398"`
		Cve2026145400 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145400"`
		Cve2026145401 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145401"`
		Cve2026145402 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145402"`
		Cve2026145403 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145403"`
		Cve2026145410 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145410"`
		Cve2026145421 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145421"`
		Cve2026145424 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145424"`
		Cve2026145426 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145426"`
		Cve2026145427 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145427"`
		Cve2026145430 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145430"`
		Cve2026145436 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145436"`
		Cve2026145439 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145439"`
		Cve2026145441 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145441"`
		Cve202620649 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-20649"`
		Cve202620700 struct {
			Apple struct {
				ExploitedStatement string `json:"ExploitedStatement"`
			} `json:"Apple"`
			Exploited        bool     `json:"Exploited"`
			ExploitedSources []string `json:"ExploitedSources"`
			Kev              struct {
				DateAdded                  string `json:"DateAdded"`
				DueDate                    string `json:"DueDate"`
				KnownRansomwareCampaignUse string `json:"KnownRansomwareCampaignUse"`
				Product                    string `json:"Product"`
				VendorProject              string `json:"VendorProject"`
			} `json:"KEV"`
		} `json:"CVE-2026-20700"`
		Cve202628935 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-28935"`
		Cve202628966 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-28966"`
		Cve202628968 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-28968"`
		Cve202628969 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-28969"`
		Cve202628991 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-28991"`
		Cve202643661 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43661"`
		Cve202643664 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43664"`
		Cve202643686 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43686"`
		Cve202643687 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43687"`
		Cve202643695 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43695"`
		Cve202643702 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43702"`
		Cve202643715 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43715"`
		Cve202643737 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43737"`
		Cve202643743 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43743"`
		Cve202643785 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43785"`
		Cve202643794 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43794"`
		Cve202664715 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64715"`
		Cve202664718 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64718"`
		Cve202664736 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64736"`
		Cve202664753 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64753"`
		Cve202664758 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64758"`
		Cve202664760 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64760"`
		Cve202664778 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64778"`
		Cve202664787 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64787"`
		Cve202665330 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65330"`
		Cve202665339 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65339"`
		Cve202665341 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65341"`
		Cve202665343 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65343"`
		Cve202665344 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65344"`
		Cve202665346 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65346"`
		Cve202665347 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65347"`
		Cve202665349 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65349"`
		Cve202665350 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65350"`
		Cve202665358 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65358"`
		Cve202665359 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65359"`
		Cve202665360 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65360"`
		Cve202665371 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65371"`
		Cve202665377 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65377"`
		Cve202665387 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65387"`
		Cve202665390 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65390"`
		Cve202665391 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65391"`
		Cve202665395 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65395"`
		Cve202665398 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65398"`
		Cve202665402 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65402"`
		Cve202665405 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65405"`
		Cve202665406 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65406"`
		Cve202665407 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65407"`
		Cve202665409 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65409"`
		Cve202665410 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65410"`
		Cve202665414 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65414"`
		Cve202665415 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65415"`
		Cve202684487 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84487"`
		Cve202684491 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84491"`
		Cve202684492 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84492"`
		Cve202684495 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84495"`
		Cve202684497 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84497"`
		Cve202684507 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84507"`
		Cve202684511 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84511"`
		Cve202684513 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84513"`
		Cve202684523 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84523"`
		Cve202684524 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84524"`
		Cve202684526 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84526"`
		Cve202684527 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84527"`
		Cve202684530 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84530"`
		Cve202684532 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84532"`
		Cve202684533 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84533"`
		Cve202684546 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84546"`
		Cve202684560 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84560"`
		Cve202684561 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84561"`
		Cve202684564 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84564"`
		Cve202684571 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84571"`
		Cve202684575 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84575"`
		Cve202684582 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84582"`
		Cve202684583 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84583"`
		Cve202684596 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84596"`
		Cve202684597 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84597"`
		Cve202684599 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84599"`
		Cve202684600 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84600"`
		Cve202684602 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84602"`
		Cve202684607 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84607"`
		Cve202684609 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84609"`
		Cve202684611 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84611"`
		Cve202684612 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84612"`
		Cve202684613 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84613"`
		Cve202684615 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84615"`
		Cve202684616 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84616"`
		Cve202684617 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84617"`
		Cve202684620 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84620"`
		Cve202684622 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84622"`
		Cve202684626 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84626"`
		Cve202684628 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84628"`
		Cve202684629 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84629"`
		Cve202684630 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84630"`
		Cve202684632 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84632"`
		Cve202684635 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84635"`
		Cve202684636 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84636"`
		Cve202686881 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86881"`
		Cve202686882 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86882"`
		Cve202686884 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86884"`
		Cve202686888 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86888"`
		Cve202686893 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86893"`
		Cve202686895 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86895"`
		Cve202686903 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86903"`
		Cve202686913 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86913"`
		Cve202686918 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86918"`
		Cve202686953 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86953"`
		Cve202686954 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86954"`
		Cve202686957 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86957"`
		Cve202686962 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86962"`
		Cve202686964 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86964"`
		Cve202686970 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86970"`
		Cve202686972 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86972"`
		Cve202686975 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86975"`
		Cve202686978 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86978"`
		Cve202686980 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86980"`
		Cve202686982 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86982"`
		Cve202686985 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86985"`
		Cve202686988 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86988"`
		Cve202686992 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86992"`
	} `json:"CVEDetails"`
	Devices struct {
		// "AppleTV11,1" cannot be unmarshalled into a struct field by encoding/json.
		// "AppleTV14,1" cannot be unmarshalled into a struct field by encoding/json.
		// "AppleTV18,1" cannot be unmarshalled into a struct field by encoding/json.
		// "AppleTV5,3" cannot be unmarshalled into a struct field by encoding/json.
		// "AppleTV6,2" cannot be unmarshalled into a struct field by encoding/json.
	} `json:"Devices"`
	LastCheck  time.Time `json:"LastCheck"`
	OSName     string    `json:"OSName"`
	OSVersions []struct {
		Latest struct {
			ActivelyExploitedCvEs []interface{} `json:"ActivelyExploitedCVEs"`
			Advisory              *struct {
				AvailableFor string    `json:"AvailableFor"`
				Csaf         string    `json:"CSAF"`
				ID           string    `json:"ID"`
				Number       string    `json:"Number"`
				Revision     string    `json:"Revision"`
				Severity     string    `json:"Severity"`
				Source       string    `json:"Source"`
				URL          string    `json:"URL"`
				Updated      time.Time `json:"Updated"`
			} `json:"Advisory,omitempty"`
			AllBuilds []string `json:"AllBuilds"`
			Build     string   `json:"Build"`
			CvEs      struct {
				Cve2026112411 *struct{} `json:"CVE-2026-112411,omitempty"`
				Cve2026113882 *struct{} `json:"CVE-2026-113882,omitempty"`
				Cve2026113920 *struct{} `json:"CVE-2026-113920,omitempty"`
				Cve2026113926 *struct{} `json:"CVE-2026-113926,omitempty"`
				Cve2026113927 *struct{} `json:"CVE-2026-113927,omitempty"`
				Cve2026113928 *struct{} `json:"CVE-2026-113928,omitempty"`
				Cve2026113931 *struct{} `json:"CVE-2026-113931,omitempty"`
				Cve2026113973 *struct{} `json:"CVE-2026-113973,omitempty"`
				Cve2026113975 *struct{} `json:"CVE-2026-113975,omitempty"`
				Cve2026113977 *struct{} `json:"CVE-2026-113977,omitempty"`
				Cve2026114001 *struct{} `json:"CVE-2026-114001,omitempty"`
				Cve2026132305 *struct{} `json:"CVE-2026-132305,omitempty"`
				Cve2026132313 *struct{} `json:"CVE-2026-132313,omitempty"`
				Cve2026132314 *struct{} `json:"CVE-2026-132314,omitempty"`
				Cve2026132330 *struct{} `json:"CVE-2026-132330,omitempty"`
				Cve2026132349 *struct{} `json:"CVE-2026-132349,omitempty"`
				Cve2026132350 *struct{} `json:"CVE-2026-132350,omitempty"`
				Cve2026132369 *struct{} `json:"CVE-2026-132369,omitempty"`
				Cve2026132386 *struct{} `json:"CVE-2026-132386,omitempty"`
				Cve2026132400 *struct{} `json:"CVE-2026-132400,omitempty"`
				Cve2026132401 *struct{} `json:"CVE-2026-132401,omitempty"`
				Cve2026132402 *struct{} `json:"CVE-2026-132402,omitempty"`
				Cve2026132403 *struct{} `json:"CVE-2026-132403,omitempty"`
				Cve2026132408 *struct{} `json:"CVE-2026-132408,omitempty"`
				Cve2026132409 *struct{} `json:"CVE-2026-132409,omitempty"`
				Cve2026132416 *struct{} `json:"CVE-2026-132416,omitempty"`
				Cve2026132418 *struct{} `json:"CVE-2026-132418,omitempty"`
				Cve2026132427 *struct{} `json:"CVE-2026-132427,omitempty"`
				Cve2026132434 *struct{} `json:"CVE-2026-132434,omitempty"`
				Cve2026132439 *struct{} `json:"CVE-2026-132439,omitempty"`
				Cve2026132441 *struct{} `json:"CVE-2026-132441,omitempty"`
				Cve2026132442 *struct{} `json:"CVE-2026-132442,omitempty"`
				Cve2026132445 *struct{} `json:"CVE-2026-132445,omitempty"`
				Cve2026132447 *struct{} `json:"CVE-2026-132447,omitempty"`
				Cve2026132463 *struct{} `json:"CVE-2026-132463,omitempty"`
				Cve2026132465 *struct{} `json:"CVE-2026-132465,omitempty"`
				Cve2026132467 *struct{} `json:"CVE-2026-132467,omitempty"`
				Cve2026132470 *struct{} `json:"CVE-2026-132470,omitempty"`
				Cve2026132483 *struct{} `json:"CVE-2026-132483,omitempty"`
				Cve2026132485 *struct{} `json:"CVE-2026-132485,omitempty"`
				Cve2026132490 *struct{} `json:"CVE-2026-132490,omitempty"`
				Cve2026132509 *struct{} `json:"CVE-2026-132509,omitempty"`
				Cve2026132511 *struct{} `json:"CVE-2026-132511,omitempty"`
				Cve2026132512 *struct{} `json:"CVE-2026-132512,omitempty"`
				Cve2026132515 *struct{} `json:"CVE-2026-132515,omitempty"`
				Cve2026132521 *struct{} `json:"CVE-2026-132521,omitempty"`
				Cve2026132524 *struct{} `json:"CVE-2026-132524,omitempty"`
				Cve2026132526 *struct{} `json:"CVE-2026-132526,omitempty"`
				Cve2026132530 *struct{} `json:"CVE-2026-132530,omitempty"`
				Cve2026132531 *struct{} `json:"CVE-2026-132531,omitempty"`
				Cve2026132534 *struct{} `json:"CVE-2026-132534,omitempty"`
				Cve2026132537 *struct{} `json:"CVE-2026-132537,omitempty"`
				Cve2026132546 *struct{} `json:"CVE-2026-132546,omitempty"`
				Cve2026132549 *struct{} `json:"CVE-2026-132549,omitempty"`
				Cve2026132552 *struct{} `json:"CVE-2026-132552,omitempty"`
				Cve2026132553 *struct{} `json:"CVE-2026-132553,omitempty"`
				Cve2026132555 *struct{} `json:"CVE-2026-132555,omitempty"`
				Cve2026132557 *struct{} `json:"CVE-2026-132557,omitempty"`
				Cve2026145386 *struct{} `json:"CVE-2026-145386,omitempty"`
				Cve2026145396 *struct{} `json:"CVE-2026-145396,omitempty"`
				Cve2026145398 *struct{} `json:"CVE-2026-145398,omitempty"`
				Cve2026145400 *struct{} `json:"CVE-2026-145400,omitempty"`
				Cve2026145401 *struct{} `json:"CVE-2026-145401,omitempty"`
				Cve2026145402 *struct{} `json:"CVE-2026-145402,omitempty"`
				Cve2026145403 *struct{} `json:"CVE-2026-145403,omitempty"`
				Cve2026145410 *struct{} `json:"CVE-2026-145410,omitempty"`
				Cve2026145421 *struct{} `json:"CVE-2026-145421,omitempty"`
				Cve2026145424 *struct{} `json:"CVE-2026-145424,omitempty"`
				Cve2026145426 *struct{} `json:"CVE-2026-145426,omitempty"`
				Cve2026145427 *struct{} `json:"CVE-2026-145427,omitempty"`
				Cve2026145430 *struct{} `json:"CVE-2026-145430,omitempty"`
				Cve2026145436 *struct{} `json:"CVE-2026-145436,omitempty"`
				Cve2026145439 *struct{} `json:"CVE-2026-145439,omitempty"`
				Cve2026145441 *struct{} `json:"CVE-2026-145441,omitempty"`
			} `json:"CVEs"`
			DaysSincePreviousRelease int       `json:"DaysSincePreviousRelease"`
			ExpirationDate           string    `json:"ExpirationDate"`
			ProductName              string    `json:"ProductName"`
			ProductVersion           string    `json:"ProductVersion"`
			ReleaseDate              time.Time `json:"ReleaseDate"`
			ReleaseType              string    `json:"ReleaseType"`
			SecurityInfo             string    `json:"SecurityInfo"`
			SecurityInfoContext      string    `json:"SecurityInfoContext"`
			SupportedDevices         []string  `json:"SupportedDevices"`
			UniqueCvEsCount          int       `json:"UniqueCVEsCount"`
			UpdateName               string    `json:"UpdateName"`
			UpdateSummary            struct {
				Priority       string `json:"Priority"`
				Recommendation string `json:"Recommendation"`
				Stats          struct {
					Critical  int `json:"Critical"`
					Exploited int `json:"Exploited"`
					High      int `json:"High"`
					Low       int `json:"Low"`
					Medium    int `json:"Medium"`
					Remote    int `json:"Remote"`
					Total     int `json:"Total"`
				} `json:"Stats"`
				Summary string `json:"Summary"`
			} `json:"UpdateSummary"`
		} `json:"Latest"`
		OSVersion        string `json:"OSVersion"`
		SecurityReleases []struct {
			ActivelyExploitedCvEs []string `json:"ActivelyExploitedCVEs"`
			Advisory              *struct {
				AvailableFor string    `json:"AvailableFor"`
				Csaf         string    `json:"CSAF"`
				ID           string    `json:"ID"`
				Number       string    `json:"Number"`
				Revision     string    `json:"Revision"`
				Severity     string    `json:"Severity"`
				Source       string    `json:"Source"`
				URL          string    `json:"URL"`
				Updated      time.Time `json:"Updated"`
			} `json:"Advisory,omitempty"`
			AllBuilds []string `json:"AllBuilds"`
			Build     string   `json:"Build"`
			CvEs      struct {
				Cve20247264  *struct{} `json:"CVE-2024-7264,omitempty"`
				Cve202514174 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2025-14174,omitempty"`
				Cve202514524 *struct{} `json:"CVE-2025-14524,omitempty"`
				Cve202531255 *struct{} `json:"CVE-2025-31255,omitempty"`
				Cve202543294 *struct{} `json:"CVE-2025-43294,omitempty"`
				Cve202543302 *struct{} `json:"CVE-2025-43302,omitempty"`
				Cve202543303 *struct{} `json:"CVE-2025-43303,omitempty"`
				Cve202543317 *struct{} `json:"CVE-2025-43317,omitempty"`
				Cve202543323 *struct{} `json:"CVE-2025-43323,omitempty"`
				Cve202543329 *struct{} `json:"CVE-2025-43329,omitempty"`
				Cve202543342 *struct{} `json:"CVE-2025-43342,omitempty"`
				Cve202543343 *struct{} `json:"CVE-2025-43343,omitempty"`
				Cve202543344 *struct{} `json:"CVE-2025-43344,omitempty"`
				Cve202543345 *struct{} `json:"CVE-2025-43345,omitempty"`
				Cve202543346 *struct{} `json:"CVE-2025-43346,omitempty"`
				Cve202543347 *struct{} `json:"CVE-2025-43347,omitempty"`
				Cve202543349 *struct{} `json:"CVE-2025-43349,omitempty"`
				Cve202543354 *struct{} `json:"CVE-2025-43354,omitempty"`
				Cve202543355 *struct{} `json:"CVE-2025-43355,omitempty"`
				Cve202543356 *struct{} `json:"CVE-2025-43356,omitempty"`
				Cve202543359 *struct{} `json:"CVE-2025-43359,omitempty"`
				Cve202543361 *struct{} `json:"CVE-2025-43361,omitempty"`
				Cve202543372 *struct{} `json:"CVE-2025-43372,omitempty"`
				Cve202543376 *struct{} `json:"CVE-2025-43376,omitempty"`
				Cve202543379 *struct{} `json:"CVE-2025-43379,omitempty"`
				Cve202543383 *struct{} `json:"CVE-2025-43383,omitempty"`
				Cve202543384 *struct{} `json:"CVE-2025-43384,omitempty"`
				Cve202543385 *struct{} `json:"CVE-2025-43385,omitempty"`
				Cve202543386 *struct{} `json:"CVE-2025-43386,omitempty"`
				Cve202543392 *struct{} `json:"CVE-2025-43392,omitempty"`
				Cve202543398 *struct{} `json:"CVE-2025-43398,omitempty"`
				Cve202543400 *struct{} `json:"CVE-2025-43400,omitempty"`
				Cve202543407 *struct{} `json:"CVE-2025-43407,omitempty"`
				Cve202543413 *struct{} `json:"CVE-2025-43413,omitempty"`
				Cve202543419 *struct{} `json:"CVE-2025-43419,omitempty"`
				Cve202543425 *struct{} `json:"CVE-2025-43425,omitempty"`
				Cve202543427 *struct{} `json:"CVE-2025-43427,omitempty"`
				Cve202543429 *struct{} `json:"CVE-2025-43429,omitempty"`
				Cve202543430 *struct{} `json:"CVE-2025-43430,omitempty"`
				Cve202543431 *struct{} `json:"CVE-2025-43431,omitempty"`
				Cve202543432 *struct{} `json:"CVE-2025-43432,omitempty"`
				Cve202543433 *struct{} `json:"CVE-2025-43433,omitempty"`
				Cve202543435 *struct{} `json:"CVE-2025-43435,omitempty"`
				Cve202543436 *struct{} `json:"CVE-2025-43436,omitempty"`
				Cve202543440 *struct{} `json:"CVE-2025-43440,omitempty"`
				Cve202543441 *struct{} `json:"CVE-2025-43441,omitempty"`
				Cve202543443 *struct{} `json:"CVE-2025-43443,omitempty"`
				Cve202543444 *struct{} `json:"CVE-2025-43444,omitempty"`
				Cve202543445 *struct{} `json:"CVE-2025-43445,omitempty"`
				Cve202543448 *struct{} `json:"CVE-2025-43448,omitempty"`
				Cve202543458 *struct{} `json:"CVE-2025-43458,omitempty"`
				Cve202543462 *struct{} `json:"CVE-2025-43462,omitempty"`
				Cve202543480 *struct{} `json:"CVE-2025-43480,omitempty"`
				Cve202543510 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2025-43510,omitempty"`
				Cve202543520 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2025-43520,omitempty"`
				Cve202543529 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2025-43529,omitempty"`
				Cve202543531  *struct{} `json:"CVE-2025-43531,omitempty"`
				Cve202543532  *struct{} `json:"CVE-2025-43532,omitempty"`
				Cve202543533  *struct{} `json:"CVE-2025-43533,omitempty"`
				Cve202543539  *struct{} `json:"CVE-2025-43539,omitempty"`
				Cve202546279  *struct{} `json:"CVE-2025-46279,omitempty"`
				Cve202546285  *struct{} `json:"CVE-2025-46285,omitempty"`
				Cve202546298  *struct{} `json:"CVE-2025-46298,omitempty"`
				Cve202546299  *struct{} `json:"CVE-2025-46299,omitempty"`
				Cve202546300  *struct{} `json:"CVE-2025-46300,omitempty"`
				Cve202546301  *struct{} `json:"CVE-2025-46301,omitempty"`
				Cve202546302  *struct{} `json:"CVE-2025-46302,omitempty"`
				Cve202546303  *struct{} `json:"CVE-2025-46303,omitempty"`
				Cve202546304  *struct{} `json:"CVE-2025-46304,omitempty"`
				Cve202546305  *struct{} `json:"CVE-2025-46305,omitempty"`
				Cve202559375  *struct{} `json:"CVE-2025-59375,omitempty"`
				Cve202564505  *struct{} `json:"CVE-2025-64505,omitempty"`
				Cve20256965   *struct{} `json:"CVE-2025-6965,omitempty"`
				Cve20259086   *struct{} `json:"CVE-2025-9086,omitempty"`
				Cve2026111497 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2026-111497,omitempty"`
				Cve2026112411 *struct{} `json:"CVE-2026-112411,omitempty"`
				Cve2026112416 *struct{} `json:"CVE-2026-112416,omitempty"`
				Cve2026112419 *struct{} `json:"CVE-2026-112419,omitempty"`
				Cve2026112425 *struct{} `json:"CVE-2026-112425,omitempty"`
				Cve2026112432 *struct{} `json:"CVE-2026-112432,omitempty"`
				Cve2026112435 *struct{} `json:"CVE-2026-112435,omitempty"`
				Cve2026112446 *struct{} `json:"CVE-2026-112446,omitempty"`
				Cve2026112450 *struct{} `json:"CVE-2026-112450,omitempty"`
				Cve2026112454 *struct{} `json:"CVE-2026-112454,omitempty"`
				Cve2026112455 *struct{} `json:"CVE-2026-112455,omitempty"`
				Cve2026112459 *struct{} `json:"CVE-2026-112459,omitempty"`
				Cve2026112463 *struct{} `json:"CVE-2026-112463,omitempty"`
				Cve2026112464 *struct{} `json:"CVE-2026-112464,omitempty"`
				Cve2026112465 *struct{} `json:"CVE-2026-112465,omitempty"`
				Cve2026112466 *struct{} `json:"CVE-2026-112466,omitempty"`
				Cve2026112468 *struct{} `json:"CVE-2026-112468,omitempty"`
				Cve2026112469 *struct{} `json:"CVE-2026-112469,omitempty"`
				Cve2026112470 *struct{} `json:"CVE-2026-112470,omitempty"`
				Cve2026112474 *struct{} `json:"CVE-2026-112474,omitempty"`
				Cve2026112476 *struct{} `json:"CVE-2026-112476,omitempty"`
				Cve2026112477 *struct{} `json:"CVE-2026-112477,omitempty"`
				Cve2026112485 *struct{} `json:"CVE-2026-112485,omitempty"`
				Cve2026112490 *struct{} `json:"CVE-2026-112490,omitempty"`
				Cve2026112491 *struct{} `json:"CVE-2026-112491,omitempty"`
				Cve2026112501 *struct{} `json:"CVE-2026-112501,omitempty"`
				Cve2026112514 *struct{} `json:"CVE-2026-112514,omitempty"`
				Cve2026112515 *struct{} `json:"CVE-2026-112515,omitempty"`
				Cve2026112516 *struct{} `json:"CVE-2026-112516,omitempty"`
				Cve2026112517 *struct{} `json:"CVE-2026-112517,omitempty"`
				Cve2026112518 *struct{} `json:"CVE-2026-112518,omitempty"`
				Cve2026112527 *struct{} `json:"CVE-2026-112527,omitempty"`
				Cve2026112546 *struct{} `json:"CVE-2026-112546,omitempty"`
				Cve2026112560 *struct{} `json:"CVE-2026-112560,omitempty"`
				Cve2026112561 *struct{} `json:"CVE-2026-112561,omitempty"`
				Cve2026112563 *struct{} `json:"CVE-2026-112563,omitempty"`
				Cve2026112566 *struct{} `json:"CVE-2026-112566,omitempty"`
				Cve2026112567 *struct{} `json:"CVE-2026-112567,omitempty"`
				Cve2026112571 *struct{} `json:"CVE-2026-112571,omitempty"`
				Cve2026112576 *struct{} `json:"CVE-2026-112576,omitempty"`
				Cve2026112595 *struct{} `json:"CVE-2026-112595,omitempty"`
				Cve2026112596 *struct{} `json:"CVE-2026-112596,omitempty"`
				Cve2026112599 *struct{} `json:"CVE-2026-112599,omitempty"`
				Cve2026112606 *struct{} `json:"CVE-2026-112606,omitempty"`
				Cve2026112608 *struct{} `json:"CVE-2026-112608,omitempty"`
				Cve2026112615 *struct{} `json:"CVE-2026-112615,omitempty"`
				Cve2026112620 *struct{} `json:"CVE-2026-112620,omitempty"`
				Cve2026112626 *struct{} `json:"CVE-2026-112626,omitempty"`
				Cve2026112637 *struct{} `json:"CVE-2026-112637,omitempty"`
				Cve2026112638 *struct{} `json:"CVE-2026-112638,omitempty"`
				Cve2026112640 *struct{} `json:"CVE-2026-112640,omitempty"`
				Cve2026112642 *struct{} `json:"CVE-2026-112642,omitempty"`
				Cve2026112655 *struct{} `json:"CVE-2026-112655,omitempty"`
				Cve2026112656 *struct{} `json:"CVE-2026-112656,omitempty"`
				Cve2026112657 *struct{} `json:"CVE-2026-112657,omitempty"`
				Cve2026112664 *struct{} `json:"CVE-2026-112664,omitempty"`
				Cve2026112665 *struct{} `json:"CVE-2026-112665,omitempty"`
				Cve2026112666 *struct{} `json:"CVE-2026-112666,omitempty"`
				Cve2026112669 *struct{} `json:"CVE-2026-112669,omitempty"`
				Cve2026112679 *struct{} `json:"CVE-2026-112679,omitempty"`
				Cve2026112684 *struct{} `json:"CVE-2026-112684,omitempty"`
				Cve2026112685 *struct{} `json:"CVE-2026-112685,omitempty"`
				Cve2026112686 *struct{} `json:"CVE-2026-112686,omitempty"`
				Cve2026112687 *struct{} `json:"CVE-2026-112687,omitempty"`
				Cve2026112689 *struct{} `json:"CVE-2026-112689,omitempty"`
				Cve2026112692 *struct{} `json:"CVE-2026-112692,omitempty"`
				Cve2026112694 *struct{} `json:"CVE-2026-112694,omitempty"`
				Cve2026112697 *struct{} `json:"CVE-2026-112697,omitempty"`
				Cve2026112705 *struct{} `json:"CVE-2026-112705,omitempty"`
				Cve2026112706 *struct{} `json:"CVE-2026-112706,omitempty"`
				Cve2026113882 *struct{} `json:"CVE-2026-113882,omitempty"`
				Cve2026113898 *struct{} `json:"CVE-2026-113898,omitempty"`
				Cve2026113904 *struct{} `json:"CVE-2026-113904,omitempty"`
				Cve2026113907 *struct{} `json:"CVE-2026-113907,omitempty"`
				Cve2026113910 *struct{} `json:"CVE-2026-113910,omitempty"`
				Cve2026113912 *struct{} `json:"CVE-2026-113912,omitempty"`
				Cve2026113915 *struct{} `json:"CVE-2026-113915,omitempty"`
				Cve2026113920 *struct{} `json:"CVE-2026-113920,omitempty"`
				Cve2026113926 *struct{} `json:"CVE-2026-113926,omitempty"`
				Cve2026113927 *struct{} `json:"CVE-2026-113927,omitempty"`
				Cve2026113928 *struct{} `json:"CVE-2026-113928,omitempty"`
				Cve2026113931 *struct{} `json:"CVE-2026-113931,omitempty"`
				Cve2026113950 *struct{} `json:"CVE-2026-113950,omitempty"`
				Cve2026113953 *struct{} `json:"CVE-2026-113953,omitempty"`
				Cve2026113963 *struct{} `json:"CVE-2026-113963,omitempty"`
				Cve2026113964 *struct{} `json:"CVE-2026-113964,omitempty"`
				Cve2026113965 *struct{} `json:"CVE-2026-113965,omitempty"`
				Cve2026113968 *struct{} `json:"CVE-2026-113968,omitempty"`
				Cve2026113969 *struct{} `json:"CVE-2026-113969,omitempty"`
				Cve2026113970 *struct{} `json:"CVE-2026-113970,omitempty"`
				Cve2026113973 *struct{} `json:"CVE-2026-113973,omitempty"`
				Cve2026113975 *struct{} `json:"CVE-2026-113975,omitempty"`
				Cve2026113977 *struct{} `json:"CVE-2026-113977,omitempty"`
				Cve2026113987 *struct{} `json:"CVE-2026-113987,omitempty"`
				Cve2026114001 *struct{} `json:"CVE-2026-114001,omitempty"`
				Cve2026114025 *struct{} `json:"CVE-2026-114025,omitempty"`
				Cve2026114026 *struct{} `json:"CVE-2026-114026,omitempty"`
				Cve2026132305 *struct{} `json:"CVE-2026-132305,omitempty"`
				Cve2026132313 *struct{} `json:"CVE-2026-132313,omitempty"`
				Cve2026132314 *struct{} `json:"CVE-2026-132314,omitempty"`
				Cve2026132330 *struct{} `json:"CVE-2026-132330,omitempty"`
				Cve2026132349 *struct{} `json:"CVE-2026-132349,omitempty"`
				Cve2026132350 *struct{} `json:"CVE-2026-132350,omitempty"`
				Cve2026132369 *struct{} `json:"CVE-2026-132369,omitempty"`
				Cve2026132386 *struct{} `json:"CVE-2026-132386,omitempty"`
				Cve2026132400 *struct{} `json:"CVE-2026-132400,omitempty"`
				Cve2026132401 *struct{} `json:"CVE-2026-132401,omitempty"`
				Cve2026132402 *struct{} `json:"CVE-2026-132402,omitempty"`
				Cve2026132403 *struct{} `json:"CVE-2026-132403,omitempty"`
				Cve2026132408 *struct{} `json:"CVE-2026-132408,omitempty"`
				Cve2026132409 *struct{} `json:"CVE-2026-132409,omitempty"`
				Cve2026132416 *struct{} `json:"CVE-2026-132416,omitempty"`
				Cve2026132418 *struct{} `json:"CVE-2026-132418,omitempty"`
				Cve2026132427 *struct{} `json:"CVE-2026-132427,omitempty"`
				Cve2026132434 *struct{} `json:"CVE-2026-132434,omitempty"`
				Cve2026132439 *struct{} `json:"CVE-2026-132439,omitempty"`
				Cve2026132441 *struct{} `json:"CVE-2026-132441,omitempty"`
				Cve2026132442 *struct{} `json:"CVE-2026-132442,omitempty"`
				Cve2026132445 *struct{} `json:"CVE-2026-132445,omitempty"`
				Cve2026132447 *struct{} `json:"CVE-2026-132447,omitempty"`
				Cve2026132463 *struct{} `json:"CVE-2026-132463,omitempty"`
				Cve2026132465 *struct{} `json:"CVE-2026-132465,omitempty"`
				Cve2026132467 *struct{} `json:"CVE-2026-132467,omitempty"`
				Cve2026132470 *struct{} `json:"CVE-2026-132470,omitempty"`
				Cve2026132483 *struct{} `json:"CVE-2026-132483,omitempty"`
				Cve2026132485 *struct{} `json:"CVE-2026-132485,omitempty"`
				Cve2026132490 *struct{} `json:"CVE-2026-132490,omitempty"`
				Cve2026132500 *struct{} `json:"CVE-2026-132500,omitempty"`
				Cve2026132505 *struct{} `json:"CVE-2026-132505,omitempty"`
				Cve2026132509 *struct{} `json:"CVE-2026-132509,omitempty"`
				Cve2026132511 *struct{} `json:"CVE-2026-132511,omitempty"`
				Cve2026132512 *struct{} `json:"CVE-2026-132512,omitempty"`
				Cve2026132515 *struct{} `json:"CVE-2026-132515,omitempty"`
				Cve2026132521 *struct{} `json:"CVE-2026-132521,omitempty"`
				Cve2026132524 *struct{} `json:"CVE-2026-132524,omitempty"`
				Cve2026132526 *struct{} `json:"CVE-2026-132526,omitempty"`
				Cve2026132530 *struct{} `json:"CVE-2026-132530,omitempty"`
				Cve2026132531 *struct{} `json:"CVE-2026-132531,omitempty"`
				Cve2026132534 *struct{} `json:"CVE-2026-132534,omitempty"`
				Cve2026132537 *struct{} `json:"CVE-2026-132537,omitempty"`
				Cve2026132546 *struct{} `json:"CVE-2026-132546,omitempty"`
				Cve2026132549 *struct{} `json:"CVE-2026-132549,omitempty"`
				Cve2026132552 *struct{} `json:"CVE-2026-132552,omitempty"`
				Cve2026132553 *struct{} `json:"CVE-2026-132553,omitempty"`
				Cve2026132555 *struct{} `json:"CVE-2026-132555,omitempty"`
				Cve2026132557 *struct{} `json:"CVE-2026-132557,omitempty"`
				Cve2026145386 *struct{} `json:"CVE-2026-145386,omitempty"`
				Cve2026145396 *struct{} `json:"CVE-2026-145396,omitempty"`
				Cve2026145398 *struct{} `json:"CVE-2026-145398,omitempty"`
				Cve2026145400 *struct{} `json:"CVE-2026-145400,omitempty"`
				Cve2026145401 *struct{} `json:"CVE-2026-145401,omitempty"`
				Cve2026145402 *struct{} `json:"CVE-2026-145402,omitempty"`
				Cve2026145403 *struct{} `json:"CVE-2026-145403,omitempty"`
				Cve2026145410 *struct{} `json:"CVE-2026-145410,omitempty"`
				Cve2026145421 *struct{} `json:"CVE-2026-145421,omitempty"`
				Cve2026145424 *struct{} `json:"CVE-2026-145424,omitempty"`
				Cve2026145426 *struct{} `json:"CVE-2026-145426,omitempty"`
				Cve2026145427 *struct{} `json:"CVE-2026-145427,omitempty"`
				Cve2026145430 *struct{} `json:"CVE-2026-145430,omitempty"`
				Cve2026145436 *struct{} `json:"CVE-2026-145436,omitempty"`
				Cve2026145439 *struct{} `json:"CVE-2026-145439,omitempty"`
				Cve2026145441 *struct{} `json:"CVE-2026-145441,omitempty"`
				Cve20261837   *struct{} `json:"CVE-2026-1837,omitempty"`
				Cve202620609  *struct{} `json:"CVE-2026-20609,omitempty"`
				Cve202620611  *struct{} `json:"CVE-2026-20611,omitempty"`
				Cve202620617  *struct{} `json:"CVE-2026-20617,omitempty"`
				Cve202620628  *struct{} `json:"CVE-2026-20628,omitempty"`
				Cve202620634  *struct{} `json:"CVE-2026-20634,omitempty"`
				Cve202620635  *struct{} `json:"CVE-2026-20635,omitempty"`
				Cve202620637  *struct{} `json:"CVE-2026-20637,omitempty"`
				Cve202620641  *struct{} `json:"CVE-2026-20641,omitempty"`
				Cve202620649  *struct{} `json:"CVE-2026-20649,omitempty"`
				Cve202620650  *struct{} `json:"CVE-2026-20650,omitempty"`
				Cve202620654  *struct{} `json:"CVE-2026-20654,omitempty"`
				Cve202620665  *struct{} `json:"CVE-2026-20665,omitempty"`
				Cve202620671  *struct{} `json:"CVE-2026-20671,omitempty"`
				Cve202620675  *struct{} `json:"CVE-2026-20675,omitempty"`
				Cve202620687  *struct{} `json:"CVE-2026-20687,omitempty"`
				Cve202620690  *struct{} `json:"CVE-2026-20690,omitempty"`
				Cve202620698  *struct{} `json:"CVE-2026-20698,omitempty"`
				Cve202620700  *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2026-20700,omitempty"`
				Cve202628822 *struct{} `json:"CVE-2026-28822,omitempty"`
				Cve202628846 *struct{} `json:"CVE-2026-28846,omitempty"`
				Cve202628847 *struct{} `json:"CVE-2026-28847,omitempty"`
				Cve202628852 *struct{} `json:"CVE-2026-28852,omitempty"`
				Cve202628859 *struct{} `json:"CVE-2026-28859,omitempty"`
				Cve202628860 *struct{} `json:"CVE-2026-28860,omitempty"`
				Cve202628863 *struct{} `json:"CVE-2026-28863,omitempty"`
				Cve202628865 *struct{} `json:"CVE-2026-28865,omitempty"`
				Cve202628867 *struct{} `json:"CVE-2026-28867,omitempty"`
				Cve202628870 *struct{} `json:"CVE-2026-28870,omitempty"`
				Cve202628878 *struct{} `json:"CVE-2026-28878,omitempty"`
				Cve202628879 *struct{} `json:"CVE-2026-28879,omitempty"`
				Cve202628882 *struct{} `json:"CVE-2026-28882,omitempty"`
				Cve202628883 *struct{} `json:"CVE-2026-28883,omitempty"`
				Cve202628886 *struct{} `json:"CVE-2026-28886,omitempty"`
				Cve202628896 *struct{} `json:"CVE-2026-28896,omitempty"`
				Cve202628897 *struct{} `json:"CVE-2026-28897,omitempty"`
				Cve202628901 *struct{} `json:"CVE-2026-28901,omitempty"`
				Cve202628902 *struct{} `json:"CVE-2026-28902,omitempty"`
				Cve202628903 *struct{} `json:"CVE-2026-28903,omitempty"`
				Cve202628904 *struct{} `json:"CVE-2026-28904,omitempty"`
				Cve202628905 *struct{} `json:"CVE-2026-28905,omitempty"`
				Cve202628907 *struct{} `json:"CVE-2026-28907,omitempty"`
				Cve202628913 *struct{} `json:"CVE-2026-28913,omitempty"`
				Cve202628917 *struct{} `json:"CVE-2026-28917,omitempty"`
				Cve202628918 *struct{} `json:"CVE-2026-28918,omitempty"`
				Cve202628920 *struct{} `json:"CVE-2026-28920,omitempty"`
				Cve202628928 *struct{} `json:"CVE-2026-28928,omitempty"`
				Cve202628931 *struct{} `json:"CVE-2026-28931,omitempty"`
				Cve202628935 *struct{} `json:"CVE-2026-28935,omitempty"`
				Cve202628940 *struct{} `json:"CVE-2026-28940,omitempty"`
				Cve202628942 *struct{} `json:"CVE-2026-28942,omitempty"`
				Cve202628943 *struct{} `json:"CVE-2026-28943,omitempty"`
				Cve202628947 *struct{} `json:"CVE-2026-28947,omitempty"`
				Cve202628953 *struct{} `json:"CVE-2026-28953,omitempty"`
				Cve202628955 *struct{} `json:"CVE-2026-28955,omitempty"`
				Cve202628956 *struct{} `json:"CVE-2026-28956,omitempty"`
				Cve202628959 *struct{} `json:"CVE-2026-28959,omitempty"`
				Cve202628966 *struct{} `json:"CVE-2026-28966,omitempty"`
				Cve202628968 *struct{} `json:"CVE-2026-28968,omitempty"`
				Cve202628969 *struct{} `json:"CVE-2026-28969,omitempty"`
				Cve202628972 *struct{} `json:"CVE-2026-28972,omitempty"`
				Cve202628974 *struct{} `json:"CVE-2026-28974,omitempty"`
				Cve202628977 *struct{} `json:"CVE-2026-28977,omitempty"`
				Cve202628979 *struct{} `json:"CVE-2026-28979,omitempty"`
				Cve202628983 *struct{} `json:"CVE-2026-28983,omitempty"`
				Cve202628984 *struct{} `json:"CVE-2026-28984,omitempty"`
				Cve202628985 *struct{} `json:"CVE-2026-28985,omitempty"`
				Cve202628986 *struct{} `json:"CVE-2026-28986,omitempty"`
				Cve202628987 *struct{} `json:"CVE-2026-28987,omitempty"`
				Cve202628990 *struct{} `json:"CVE-2026-28990,omitempty"`
				Cve202628991 *struct{} `json:"CVE-2026-28991,omitempty"`
				Cve202628992 *struct{} `json:"CVE-2026-28992,omitempty"`
				Cve202628994 *struct{} `json:"CVE-2026-28994,omitempty"`
				Cve202628995 *struct{} `json:"CVE-2026-28995,omitempty"`
				Cve202628996 *struct{} `json:"CVE-2026-28996,omitempty"`
				Cve20263783  *struct{} `json:"CVE-2026-3783,omitempty"`
				Cve20263784  *struct{} `json:"CVE-2026-3784,omitempty"`
				Cve202639868 *struct{} `json:"CVE-2026-39868,omitempty"`
				Cve202639869 *struct{} `json:"CVE-2026-39869,omitempty"`
				Cve202639872 *struct{} `json:"CVE-2026-39872,omitempty"`
				Cve202639877 *struct{} `json:"CVE-2026-39877,omitempty"`
				Cve202643653 *struct{} `json:"CVE-2026-43653,omitempty"`
				Cve202643654 *struct{} `json:"CVE-2026-43654,omitempty"`
				Cve202643655 *struct{} `json:"CVE-2026-43655,omitempty"`
				Cve202643658 *struct{} `json:"CVE-2026-43658,omitempty"`
				Cve202643660 *struct{} `json:"CVE-2026-43660,omitempty"`
				Cve202643661 *struct{} `json:"CVE-2026-43661,omitempty"`
				Cve202643663 *struct{} `json:"CVE-2026-43663,omitempty"`
				Cve202643664 *struct{} `json:"CVE-2026-43664,omitempty"`
				Cve202643666 *struct{} `json:"CVE-2026-43666,omitempty"`
				Cve202643668 *struct{} `json:"CVE-2026-43668,omitempty"`
				Cve202643673 *struct{} `json:"CVE-2026-43673,omitempty"`
				Cve202643686 *struct{} `json:"CVE-2026-43686,omitempty"`
				Cve202643687 *struct{} `json:"CVE-2026-43687,omitempty"`
				Cve202643695 *struct{} `json:"CVE-2026-43695,omitempty"`
				Cve202643699 *struct{} `json:"CVE-2026-43699,omitempty"`
				Cve202643700 *struct{} `json:"CVE-2026-43700,omitempty"`
				Cve202643701 *struct{} `json:"CVE-2026-43701,omitempty"`
				Cve202643702 *struct{} `json:"CVE-2026-43702,omitempty"`
				Cve202643703 *struct{} `json:"CVE-2026-43703,omitempty"`
				Cve202643704 *struct{} `json:"CVE-2026-43704,omitempty"`
				Cve202643705 *struct{} `json:"CVE-2026-43705,omitempty"`
				Cve202643706 *struct{} `json:"CVE-2026-43706,omitempty"`
				Cve202643707 *struct{} `json:"CVE-2026-43707,omitempty"`
				Cve202643708 *struct{} `json:"CVE-2026-43708,omitempty"`
				Cve202643709 *struct{} `json:"CVE-2026-43709,omitempty"`
				Cve202643711 *struct{} `json:"CVE-2026-43711,omitempty"`
				Cve202643712 *struct{} `json:"CVE-2026-43712,omitempty"`
				Cve202643713 *struct{} `json:"CVE-2026-43713,omitempty"`
				Cve202643715 *struct{} `json:"CVE-2026-43715,omitempty"`
				Cve202643717 *struct{} `json:"CVE-2026-43717,omitempty"`
				Cve202643718 *struct{} `json:"CVE-2026-43718,omitempty"`
				Cve202643720 *struct{} `json:"CVE-2026-43720,omitempty"`
				Cve202643721 *struct{} `json:"CVE-2026-43721,omitempty"`
				Cve202643723 *struct{} `json:"CVE-2026-43723,omitempty"`
				Cve202643724 *struct{} `json:"CVE-2026-43724,omitempty"`
				Cve202643725 *struct{} `json:"CVE-2026-43725,omitempty"`
				Cve202643726 *struct{} `json:"CVE-2026-43726,omitempty"`
				Cve202643729 *struct{} `json:"CVE-2026-43729,omitempty"`
				Cve202643730 *struct{} `json:"CVE-2026-43730,omitempty"`
				Cve202643731 *struct{} `json:"CVE-2026-43731,omitempty"`
				Cve202643732 *struct{} `json:"CVE-2026-43732,omitempty"`
				Cve202643734 *struct{} `json:"CVE-2026-43734,omitempty"`
				Cve202643735 *struct{} `json:"CVE-2026-43735,omitempty"`
				Cve202643737 *struct{} `json:"CVE-2026-43737,omitempty"`
				Cve202643739 *struct{} `json:"CVE-2026-43739,omitempty"`
				Cve202643740 *struct{} `json:"CVE-2026-43740,omitempty"`
				Cve202643742 *struct{} `json:"CVE-2026-43742,omitempty"`
				Cve202643743 *struct{} `json:"CVE-2026-43743,omitempty"`
				Cve202643744 *struct{} `json:"CVE-2026-43744,omitempty"`
				Cve202643745 *struct{} `json:"CVE-2026-43745,omitempty"`
				Cve202643769 *struct{} `json:"CVE-2026-43769,omitempty"`
				Cve202643770 *struct{} `json:"CVE-2026-43770,omitempty"`
				Cve202643778 *struct{} `json:"CVE-2026-43778,omitempty"`
				Cve202643780 *struct{} `json:"CVE-2026-43780,omitempty"`
				Cve202643785 *struct{} `json:"CVE-2026-43785,omitempty"`
				Cve202643794 *struct{} `json:"CVE-2026-43794,omitempty"`
				Cve202643796 *struct{} `json:"CVE-2026-43796,omitempty"`
				Cve202643799 *struct{} `json:"CVE-2026-43799,omitempty"`
				Cve202643800 *struct{} `json:"CVE-2026-43800,omitempty"`
				Cve202643801 *struct{} `json:"CVE-2026-43801,omitempty"`
				Cve202643803 *struct{} `json:"CVE-2026-43803,omitempty"`
				Cve202643807 *struct{} `json:"CVE-2026-43807,omitempty"`
				Cve202643808 *struct{} `json:"CVE-2026-43808,omitempty"`
				Cve202643810 *struct{} `json:"CVE-2026-43810,omitempty"`
				Cve202643812 *struct{} `json:"CVE-2026-43812,omitempty"`
				Cve202643813 *struct{} `json:"CVE-2026-43813,omitempty"`
				Cve202643814 *struct{} `json:"CVE-2026-43814,omitempty"`
				Cve202643816 *struct{} `json:"CVE-2026-43816,omitempty"`
				Cve202643817 *struct{} `json:"CVE-2026-43817,omitempty"`
				Cve202643821 *struct{} `json:"CVE-2026-43821,omitempty"`
				Cve202643822 *struct{} `json:"CVE-2026-43822,omitempty"`
				Cve202664692 *struct{} `json:"CVE-2026-64692,omitempty"`
				Cve202664693 *struct{} `json:"CVE-2026-64693,omitempty"`
				Cve202664700 *struct{} `json:"CVE-2026-64700,omitempty"`
				Cve202664709 *struct{} `json:"CVE-2026-64709,omitempty"`
				Cve202664713 *struct{} `json:"CVE-2026-64713,omitempty"`
				Cve202664715 *struct{} `json:"CVE-2026-64715,omitempty"`
				Cve202664716 *struct{} `json:"CVE-2026-64716,omitempty"`
				Cve202664717 *struct{} `json:"CVE-2026-64717,omitempty"`
				Cve202664718 *struct{} `json:"CVE-2026-64718,omitempty"`
				Cve202664719 *struct{} `json:"CVE-2026-64719,omitempty"`
				Cve202664720 *struct{} `json:"CVE-2026-64720,omitempty"`
				Cve202664721 *struct{} `json:"CVE-2026-64721,omitempty"`
				Cve202664724 *struct{} `json:"CVE-2026-64724,omitempty"`
				Cve202664725 *struct{} `json:"CVE-2026-64725,omitempty"`
				Cve202664726 *struct{} `json:"CVE-2026-64726,omitempty"`
				Cve202664727 *struct{} `json:"CVE-2026-64727,omitempty"`
				Cve202664728 *struct{} `json:"CVE-2026-64728,omitempty"`
				Cve202664729 *struct{} `json:"CVE-2026-64729,omitempty"`
				Cve202664730 *struct{} `json:"CVE-2026-64730,omitempty"`
				Cve202664733 *struct{} `json:"CVE-2026-64733,omitempty"`
				Cve202664735 *struct{} `json:"CVE-2026-64735,omitempty"`
				Cve202664736 *struct{} `json:"CVE-2026-64736,omitempty"`
				Cve202664739 *struct{} `json:"CVE-2026-64739,omitempty"`
				Cve202664740 *struct{} `json:"CVE-2026-64740,omitempty"`
				Cve202664741 *struct{} `json:"CVE-2026-64741,omitempty"`
				Cve202664742 *struct{} `json:"CVE-2026-64742,omitempty"`
				Cve202664743 *struct{} `json:"CVE-2026-64743,omitempty"`
				Cve202664747 *struct{} `json:"CVE-2026-64747,omitempty"`
				Cve202664751 *struct{} `json:"CVE-2026-64751,omitempty"`
				Cve202664753 *struct{} `json:"CVE-2026-64753,omitempty"`
				Cve202664754 *struct{} `json:"CVE-2026-64754,omitempty"`
				Cve202664758 *struct{} `json:"CVE-2026-64758,omitempty"`
				Cve202664760 *struct{} `json:"CVE-2026-64760,omitempty"`
				Cve202664763 *struct{} `json:"CVE-2026-64763,omitempty"`
				Cve202664764 *struct{} `json:"CVE-2026-64764,omitempty"`
				Cve202664765 *struct{} `json:"CVE-2026-64765,omitempty"`
				Cve202664766 *struct{} `json:"CVE-2026-64766,omitempty"`
				Cve202664768 *struct{} `json:"CVE-2026-64768,omitempty"`
				Cve202664769 *struct{} `json:"CVE-2026-64769,omitempty"`
				Cve202664770 *struct{} `json:"CVE-2026-64770,omitempty"`
				Cve202664771 *struct{} `json:"CVE-2026-64771,omitempty"`
				Cve202664772 *struct{} `json:"CVE-2026-64772,omitempty"`
				Cve202664774 *struct{} `json:"CVE-2026-64774,omitempty"`
				Cve202664775 *struct{} `json:"CVE-2026-64775,omitempty"`
				Cve202664778 *struct{} `json:"CVE-2026-64778,omitempty"`
				Cve202664787 *struct{} `json:"CVE-2026-64787,omitempty"`
				Cve202665330 *struct{} `json:"CVE-2026-65330,omitempty"`
				Cve202665339 *struct{} `json:"CVE-2026-65339,omitempty"`
				Cve202665341 *struct{} `json:"CVE-2026-65341,omitempty"`
				Cve202665343 *struct{} `json:"CVE-2026-65343,omitempty"`
				Cve202665344 *struct{} `json:"CVE-2026-65344,omitempty"`
				Cve202665346 *struct{} `json:"CVE-2026-65346,omitempty"`
				Cve202665347 *struct{} `json:"CVE-2026-65347,omitempty"`
				Cve202665349 *struct{} `json:"CVE-2026-65349,omitempty"`
				Cve202665350 *struct{} `json:"CVE-2026-65350,omitempty"`
				Cve202665357 *struct{} `json:"CVE-2026-65357,omitempty"`
				Cve202665358 *struct{} `json:"CVE-2026-65358,omitempty"`
				Cve202665359 *struct{} `json:"CVE-2026-65359,omitempty"`
				Cve202665360 *struct{} `json:"CVE-2026-65360,omitempty"`
				Cve202665371 *struct{} `json:"CVE-2026-65371,omitempty"`
				Cve202665377 *struct{} `json:"CVE-2026-65377,omitempty"`
				Cve202665387 *struct{} `json:"CVE-2026-65387,omitempty"`
				Cve202665390 *struct{} `json:"CVE-2026-65390,omitempty"`
				Cve202665391 *struct{} `json:"CVE-2026-65391,omitempty"`
				Cve202665395 *struct{} `json:"CVE-2026-65395,omitempty"`
				Cve202665398 *struct{} `json:"CVE-2026-65398,omitempty"`
				Cve202665402 *struct{} `json:"CVE-2026-65402,omitempty"`
				Cve202665405 *struct{} `json:"CVE-2026-65405,omitempty"`
				Cve202665406 *struct{} `json:"CVE-2026-65406,omitempty"`
				Cve202665407 *struct{} `json:"CVE-2026-65407,omitempty"`
				Cve202665409 *struct{} `json:"CVE-2026-65409,omitempty"`
				Cve202665410 *struct{} `json:"CVE-2026-65410,omitempty"`
				Cve202665414 *struct{} `json:"CVE-2026-65414,omitempty"`
				Cve202665415 *struct{} `json:"CVE-2026-65415,omitempty"`
				Cve202684487 *struct{} `json:"CVE-2026-84487,omitempty"`
				Cve202684491 *struct{} `json:"CVE-2026-84491,omitempty"`
				Cve202684492 *struct{} `json:"CVE-2026-84492,omitempty"`
				Cve202684495 *struct{} `json:"CVE-2026-84495,omitempty"`
				Cve202684497 *struct{} `json:"CVE-2026-84497,omitempty"`
				Cve202684507 *struct{} `json:"CVE-2026-84507,omitempty"`
				Cve202684511 *struct{} `json:"CVE-2026-84511,omitempty"`
				Cve202684513 *struct{} `json:"CVE-2026-84513,omitempty"`
				Cve202684523 *struct{} `json:"CVE-2026-84523,omitempty"`
				Cve202684524 *struct{} `json:"CVE-2026-84524,omitempty"`
				Cve202684526 *struct{} `json:"CVE-2026-84526,omitempty"`
				Cve202684527 *struct{} `json:"CVE-2026-84527,omitempty"`
				Cve202684530 *struct{} `json:"CVE-2026-84530,omitempty"`
				Cve202684532 *struct{} `json:"CVE-2026-84532,omitempty"`
				Cve202684533 *struct{} `json:"CVE-2026-84533,omitempty"`
				Cve202684546 *struct{} `json:"CVE-2026-84546,omitempty"`
				Cve202684560 *struct{} `json:"CVE-2026-84560,omitempty"`
				Cve202684561 *struct{} `json:"CVE-2026-84561,omitempty"`
				Cve202684564 *struct{} `json:"CVE-2026-84564,omitempty"`
				Cve202684571 *struct{} `json:"CVE-2026-84571,omitempty"`
				Cve202684575 *struct{} `json:"CVE-2026-84575,omitempty"`
				Cve202684582 *struct{} `json:"CVE-2026-84582,omitempty"`
				Cve202684583 *struct{} `json:"CVE-2026-84583,omitempty"`
				Cve202684596 *struct{} `json:"CVE-2026-84596,omitempty"`
				Cve202684597 *struct{} `json:"CVE-2026-84597,omitempty"`
				Cve202684599 *struct{} `json:"CVE-2026-84599,omitempty"`
				Cve202684600 *struct{} `json:"CVE-2026-84600,omitempty"`
				Cve202684602 *struct{} `json:"CVE-2026-84602,omitempty"`
				Cve202684607 *struct{} `json:"CVE-2026-84607,omitempty"`
				Cve202684609 *struct{} `json:"CVE-2026-84609,omitempty"`
				Cve202684611 *struct{} `json:"CVE-2026-84611,omitempty"`
				Cve202684612 *struct{} `json:"CVE-2026-84612,omitempty"`
				Cve202684613 *struct{} `json:"CVE-2026-84613,omitempty"`
				Cve202684615 *struct{} `json:"CVE-2026-84615,omitempty"`
				Cve202684616 *struct{} `json:"CVE-2026-84616,omitempty"`
				Cve202684617 *struct{} `json:"CVE-2026-84617,omitempty"`
				Cve202684620 *struct{} `json:"CVE-2026-84620,omitempty"`
				Cve202684622 *struct{} `json:"CVE-2026-84622,omitempty"`
				Cve202684626 *struct{} `json:"CVE-2026-84626,omitempty"`
				Cve202684628 *struct{} `json:"CVE-2026-84628,omitempty"`
				Cve202684629 *struct{} `json:"CVE-2026-84629,omitempty"`
				Cve202684630 *struct{} `json:"CVE-2026-84630,omitempty"`
				Cve202684632 *struct{} `json:"CVE-2026-84632,omitempty"`
				Cve202684635 *struct{} `json:"CVE-2026-84635,omitempty"`
				Cve202684636 *struct{} `json:"CVE-2026-84636,omitempty"`
				Cve202686881 *struct{} `json:"CVE-2026-86881,omitempty"`
				Cve202686882 *struct{} `json:"CVE-2026-86882,omitempty"`
				Cve202686884 *struct{} `json:"CVE-2026-86884,omitempty"`
				Cve202686888 *struct{} `json:"CVE-2026-86888,omitempty"`
				Cve202686893 *struct{} `json:"CVE-2026-86893,omitempty"`
				Cve202686895 *struct{} `json:"CVE-2026-86895,omitempty"`
				Cve202686903 *struct{} `json:"CVE-2026-86903,omitempty"`
				Cve202686913 *struct{} `json:"CVE-2026-86913,omitempty"`
				Cve202686918 *struct{} `json:"CVE-2026-86918,omitempty"`
				Cve202686953 *struct{} `json:"CVE-2026-86953,omitempty"`
				Cve202686954 *struct{} `json:"CVE-2026-86954,omitempty"`
				Cve202686957 *struct{} `json:"CVE-2026-86957,omitempty"`
				Cve202686962 *struct{} `json:"CVE-2026-86962,omitempty"`
				Cve202686964 *struct{} `json:"CVE-2026-86964,omitempty"`
				Cve202686970 *struct{} `json:"CVE-2026-86970,omitempty"`
				Cve202686972 *struct{} `json:"CVE-2026-86972,omitempty"`
				Cve202686975 *struct{} `json:"CVE-2026-86975,omitempty"`
				Cve202686978 *struct{} `json:"CVE-2026-86978,omitempty"`
				Cve202686980 *struct{} `json:"CVE-2026-86980,omitempty"`
				Cve202686982 *struct{} `json:"CVE-2026-86982,omitempty"`
				Cve202686985 *struct{} `json:"CVE-2026-86985,omitempty"`
				Cve202686988 *struct{} `json:"CVE-2026-86988,omitempty"`
				Cve202686992 *struct{} `json:"CVE-2026-86992,omitempty"`
			} `json:"CVEs"`
			DaysSincePreviousRelease int       `json:"DaysSincePreviousRelease"`
			ExpirationDate           string    `json:"ExpirationDate,omitempty"`
			ProductName              string    `json:"ProductName"`
			ProductVersion           string    `json:"ProductVersion"`
			ReleaseDate              time.Time `json:"ReleaseDate"`
			ReleaseType              string    `json:"ReleaseType"`
			SecurityInfo             string    `json:"SecurityInfo"`
			SecurityInfoContext      string    `json:"SecurityInfoContext"`
			SupersededBy             *struct {
				Build          string    `json:"Build"`
				DaysLater      int       `json:"DaysLater"`
				ProductVersion string    `json:"ProductVersion"`
				ReleaseDate    time.Time `json:"ReleaseDate"`
			} `json:"SupersededBy,omitempty"`
			SupportedDevices []string `json:"SupportedDevices"`
			UniqueCvEsCount  int      `json:"UniqueCVEsCount"`
			UpdateName       string   `json:"UpdateName"`
			UpdateSummary    struct {
				Priority       string `json:"Priority"`
				Recommendation string `json:"Recommendation"`
				Stats          struct {
					Critical           int `json:"Critical"`
					Exploited          int `json:"Exploited"`
					ExploitedElsewhere int `json:"ExploitedElsewhere,omitempty"`
					High               int `json:"High"`
					Low                int `json:"Low"`
					Medium             int `json:"Medium"`
					Remote             int `json:"Remote"`
					Total              int `json:"Total"`
				} `json:"Stats"`
				Summary string `json:"Summary"`
			} `json:"UpdateSummary"`
		} `json:"SecurityReleases"`
	} `json:"OSVersions"`
	SchemaVersion string `json:"SchemaVersion"`
	Sources       struct {
		Apple struct {
			Format    string    `json:"Format"`
			Layer     int       `json:"Layer"`
			Name      string    `json:"Name"`
			Retrieved time.Time `json:"Retrieved"`
			URL       string    `json:"URL"`
		} `json:"Apple"`
		Kev struct {
			Layer   int    `json:"Layer"`
			Name    string `json:"Name"`
			URL     string `json:"URL"`
			Version string `json:"Version"`
		} `json:"KEV"`
	} `json:"Sources"`
	UpdateHash string `json:"UpdateHash"`
	Version    string `json:"Version"`
}
