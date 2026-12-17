package models

import (
	"time"
)

type MacOSV2FeedResponse struct {
	BackgroundSecurityImprovements struct {
		_26 []struct {
			Build               string      `json:"Build"`
			CvEs                []string    `json:"CVEs"`
			DeviceScope         string      `json:"DeviceScope"`
			DocumentationID     interface{} `json:"DocumentationID"`
			PostingDate         string      `json:"PostingDate"`
			PrerequisiteBuild   string      `json:"PrerequisiteBuild"`
			PrerequisiteVersion interface{} `json:"PrerequisiteVersion"`
			SecurityInfo        string      `json:"SecurityInfo"`
			SupersededBy        struct {
				Build          string    `json:"Build"`
				DaysLater      int       `json:"DaysLater"`
				ProductVersion string    `json:"ProductVersion"`
				ReleaseDate    time.Time `json:"ReleaseDate"`
			} `json:"SupersededBy"`
			SupportedDevices []string `json:"SupportedDevices"`
			Version          string   `json:"Version"`
			VersionExtra     string   `json:"VersionExtra"`
		} `json:"26"`
	} `json:"BackgroundSecurityImprovements"`
	CveDetails struct {
		Cve20195598 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2019-5598"`
		Cve202130883 struct {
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
		} `json:"CVE-2021-30883"`
		Cve202130952 struct {
			Exploited        bool     `json:"Exploited"`
			ExploitedSources []string `json:"ExploitedSources"`
			Kev              struct {
				DateAdded                  string `json:"DateAdded"`
				DueDate                    string `json:"DueDate"`
				KnownRansomwareCampaignUse string `json:"KnownRansomwareCampaignUse"`
				Product                    string `json:"Product"`
				VendorProject              string `json:"VendorProject"`
			} `json:"KEV"`
		} `json:"CVE-2021-30952"`
		Cve202222587 struct {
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
		} `json:"CVE-2022-22587"`
		Cve202222620 struct {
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
		} `json:"CVE-2022-22620"`
		Cve202222674 struct {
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
		} `json:"CVE-2022-22674"`
		Cve202222675 struct {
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
		} `json:"CVE-2022-22675"`
		Cve20222294 struct {
			Exploited        bool     `json:"Exploited"`
			ExploitedSources []string `json:"ExploitedSources"`
			Kev              struct {
				DateAdded                  string `json:"DateAdded"`
				DueDate                    string `json:"DueDate"`
				KnownRansomwareCampaignUse string `json:"KnownRansomwareCampaignUse"`
				Product                    string `json:"Product"`
				VendorProject              string `json:"VendorProject"`
			} `json:"KEV"`
		} `json:"CVE-2022-2294"`
		Cve202226704 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2022-26704"`
		Cve202232793 struct {
			Exploited        bool     `json:"Exploited"`
			ExploitedSources []string `json:"ExploitedSources"`
			Kev              struct {
				DateAdded                  string `json:"DateAdded"`
				DueDate                    string `json:"DueDate"`
				KnownRansomwareCampaignUse string `json:"KnownRansomwareCampaignUse"`
				Product                    string `json:"Product"`
				VendorProject              string `json:"VendorProject"`
			} `json:"KEV"`
		} `json:"CVE-2022-32793"`
		Cve202232893 struct {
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
		} `json:"CVE-2022-32893"`
		Cve202232894 struct {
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
		} `json:"CVE-2022-32894"`
		Cve202232917 struct {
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
		} `json:"CVE-2022-32917"`
		Cve20223437 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2022-3437"`
		Cve202242856 struct {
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
		} `json:"CVE-2022-42856"`
		Cve202248503 struct {
			Exploited        bool     `json:"Exploited"`
			ExploitedSources []string `json:"ExploitedSources"`
			Kev              struct {
				DateAdded                  string `json:"DateAdded"`
				DueDate                    string `json:"DueDate"`
				KnownRansomwareCampaignUse string `json:"KnownRansomwareCampaignUse"`
				Product                    string `json:"Product"`
				VendorProject              string `json:"VendorProject"`
			} `json:"KEV"`
		} `json:"CVE-2022-48503"`
		Cve202248618 struct {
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
		} `json:"CVE-2022-48618"`
		Cve202323529 struct {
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
		} `json:"CVE-2023-23529"`
		Cve202328204 struct {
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
		} `json:"CVE-2023-28204"`
		Cve202328205 struct {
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
		} `json:"CVE-2023-28205"`
		Cve202328206 struct {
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
		} `json:"CVE-2023-28206"`
		Cve202332373 struct {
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
		} `json:"CVE-2023-32373"`
		Cve202332409 struct {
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
		} `json:"CVE-2023-32409"`
		Cve202332434 struct {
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
		} `json:"CVE-2023-32434"`
		Cve202332435 struct {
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
		} `json:"CVE-2023-32435"`
		Cve202332439 struct {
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
		} `json:"CVE-2023-32439"`
		Cve202337450 struct {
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
		} `json:"CVE-2023-37450"`
		Cve202338606 struct {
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
		} `json:"CVE-2023-38606"`
		Cve202341064 struct {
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
		} `json:"CVE-2023-41064"`
		Cve202341990 struct {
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
		} `json:"CVE-2023-41990"`
		Cve202341991 struct {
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
		} `json:"CVE-2023-41991"`
		Cve202341992 struct {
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
		} `json:"CVE-2023-41992"`
		Cve202341993 struct {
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
		} `json:"CVE-2023-41993"`
		Cve202342916 struct {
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
		} `json:"CVE-2023-42916"`
		Cve202342917 struct {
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
		} `json:"CVE-2023-42917"`
		Cve202343000 struct {
			Exploited        bool     `json:"Exploited"`
			ExploitedSources []string `json:"ExploitedSources"`
			Kev              struct {
				DateAdded                  string `json:"DateAdded"`
				DueDate                    string `json:"DueDate"`
				KnownRansomwareCampaignUse string `json:"KnownRansomwareCampaignUse"`
				Product                    string `json:"Product"`
				VendorProject              string `json:"VendorProject"`
			} `json:"KEV"`
		} `json:"CVE-2023-43000"`
		Cve202423222 struct {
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
		} `json:"CVE-2024-23222"`
		Cve202423225 struct {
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
		} `json:"CVE-2024-23225"`
		Cve202423296 struct {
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
		} `json:"CVE-2024-23296"`
		Cve202427834 struct {
			Exploited        bool     `json:"Exploited"`
			ExploitedSources []string `json:"ExploitedSources"`
			Kev              struct {
				DateAdded                  string `json:"DateAdded"`
				DueDate                    string `json:"DueDate"`
				KnownRansomwareCampaignUse string `json:"KnownRansomwareCampaignUse"`
				Product                    string `json:"Product"`
				VendorProject              string `json:"VendorProject"`
			} `json:"KEV"`
		} `json:"CVE-2024-27834"`
		Cve202444308 struct {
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
		} `json:"CVE-2024-44308"`
		Cve202444309 struct {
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
		} `json:"CVE-2024-44309"`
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
		Cve202524085 struct {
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
		} `json:"CVE-2025-24085"`
		Cve202524201 struct {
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
		} `json:"CVE-2025-24201"`
		Cve202531200 struct {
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
		} `json:"CVE-2025-31200"`
		Cve202531201 struct {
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
		} `json:"CVE-2025-31201"`
		Cve202531277 struct {
			Exploited        bool     `json:"Exploited"`
			ExploitedSources []string `json:"ExploitedSources"`
			Kev              struct {
				DateAdded                  string `json:"DateAdded"`
				DueDate                    string `json:"DueDate"`
				KnownRansomwareCampaignUse string `json:"KnownRansomwareCampaignUse"`
				Product                    string `json:"Product"`
				VendorProject              string `json:"VendorProject"`
			} `json:"KEV"`
		} `json:"CVE-2025-31277"`
		Cve202543200 struct {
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
		} `json:"CVE-2025-43200"`
		Cve202543300 struct {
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
		} `json:"CVE-2025-43300"`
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
		Cve20256558 struct {
			Exploited        bool     `json:"Exploited"`
			ExploitedSources []string `json:"ExploitedSources"`
			Kev              struct {
				DateAdded                  string `json:"DateAdded"`
				DueDate                    string `json:"DueDate"`
				KnownRansomwareCampaignUse string `json:"KnownRansomwareCampaignUse"`
				Product                    string `json:"Product"`
				VendorProject              string `json:"VendorProject"`
			} `json:"KEV"`
		} `json:"CVE-2025-6558"`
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
		Cve2026112410 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112410"`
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
		Cve2026112412 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112412"`
		Cve2026112413 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112413"`
		Cve2026112414 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112414"`
		Cve2026112415 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112415"`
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
		Cve2026112420 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112420"`
		Cve2026112421 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112421"`
		Cve2026112422 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112422"`
		Cve2026112423 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112423"`
		Cve2026112424 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112424"`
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
		Cve2026112427 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112427"`
		Cve2026112428 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112428"`
		Cve2026112429 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112429"`
		Cve2026112430 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112430"`
		Cve2026112431 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112431"`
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
		Cve2026112434 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112434"`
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
		Cve2026112436 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112436"`
		Cve2026112437 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112437"`
		Cve2026112438 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112438"`
		Cve2026112439 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112439"`
		Cve2026112441 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112441"`
		Cve2026112442 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112442"`
		Cve2026112443 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112443"`
		Cve2026112444 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112444"`
		Cve2026112445 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112445"`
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
		Cve2026112447 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112447"`
		Cve2026112448 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112448"`
		Cve2026112449 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112449"`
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
		Cve2026112451 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112451"`
		Cve2026112452 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112452"`
		Cve2026112453 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112453"`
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
		Cve2026112456 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112456"`
		Cve2026112457 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112457"`
		Cve2026112458 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112458"`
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
		Cve2026112460 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112460"`
		Cve2026112461 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112461"`
		Cve2026112462 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112462"`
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
		Cve2026112467 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112467"`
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
		Cve2026112471 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112471"`
		Cve2026112473 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112473"`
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
		Cve2026112475 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112475"`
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
		Cve2026112478 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112478"`
		Cve2026112479 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112479"`
		Cve2026112480 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112480"`
		Cve2026112481 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112481"`
		Cve2026112482 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112482"`
		Cve2026112483 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112483"`
		Cve2026112484 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112484"`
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
		Cve2026112486 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112486"`
		Cve2026112487 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112487"`
		Cve2026112488 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112488"`
		Cve2026112489 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112489"`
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
		Cve2026112492 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112492"`
		Cve2026112493 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112493"`
		Cve2026112494 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112494"`
		Cve2026112495 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112495"`
		Cve2026112497 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112497"`
		Cve2026112498 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112498"`
		Cve2026112500 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112500"`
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
		Cve2026112502 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112502"`
		Cve2026112504 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112504"`
		Cve2026112505 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112505"`
		Cve2026112506 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112506"`
		Cve2026112508 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112508"`
		Cve2026112509 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112509"`
		Cve2026112510 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112510"`
		Cve2026112511 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112511"`
		Cve2026112512 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112512"`
		Cve2026112513 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112513"`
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
		Cve2026112519 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112519"`
		Cve2026112521 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112521"`
		Cve2026112522 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112522"`
		Cve2026112523 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112523"`
		Cve2026112524 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112524"`
		Cve2026112525 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112525"`
		Cve2026112526 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112526"`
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
		Cve2026112528 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112528"`
		Cve2026112529 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112529"`
		Cve2026112530 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112530"`
		Cve2026112531 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112531"`
		Cve2026112532 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112532"`
		Cve2026112533 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112533"`
		Cve2026112534 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112534"`
		Cve2026112535 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112535"`
		Cve2026112536 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112536"`
		Cve2026112537 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112537"`
		Cve2026112538 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112538"`
		Cve2026112539 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112539"`
		Cve2026112540 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112540"`
		Cve2026112541 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112541"`
		Cve2026112542 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112542"`
		Cve2026112543 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112543"`
		Cve2026112544 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112544"`
		Cve2026112545 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112545"`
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
		Cve2026112548 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112548"`
		Cve2026112549 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112549"`
		Cve2026112550 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112550"`
		Cve2026112551 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112551"`
		Cve2026112552 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112552"`
		Cve2026112553 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112553"`
		Cve2026112554 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112554"`
		Cve2026112555 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112555"`
		Cve2026112556 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112556"`
		Cve2026112557 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112557"`
		Cve2026112558 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112558"`
		Cve2026112559 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112559"`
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
		Cve2026112562 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112562"`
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
		Cve2026112565 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112565"`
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
		Cve2026112568 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112568"`
		Cve2026112569 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112569"`
		Cve2026112570 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112570"`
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
		Cve2026112573 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112573"`
		Cve2026112574 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112574"`
		Cve2026112575 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112575"`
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
		Cve2026112577 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112577"`
		Cve2026112578 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112578"`
		Cve2026112579 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112579"`
		Cve2026112580 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112580"`
		Cve2026112581 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112581"`
		Cve2026112583 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112583"`
		Cve2026112584 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112584"`
		Cve2026112586 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112586"`
		Cve2026112587 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112587"`
		Cve2026112588 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112588"`
		Cve2026112589 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112589"`
		Cve2026112590 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112590"`
		Cve2026112591 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112591"`
		Cve2026112592 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112592"`
		Cve2026112593 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112593"`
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
		Cve2026112597 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112597"`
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
		Cve2026112601 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112601"`
		Cve2026112604 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112604"`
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
		Cve2026112607 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112607"`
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
		Cve2026112610 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112610"`
		Cve2026112611 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112611"`
		Cve2026112614 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112614"`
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
		Cve2026112616 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112616"`
		Cve2026112617 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112617"`
		Cve2026112619 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112619"`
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
		Cve2026112621 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112621"`
		Cve2026112622 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112622"`
		Cve2026112623 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112623"`
		Cve2026112624 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112624"`
		Cve2026112625 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112625"`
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
		Cve2026112627 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112627"`
		Cve2026112628 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112628"`
		Cve2026112629 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112629"`
		Cve2026112630 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112630"`
		Cve2026112631 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112631"`
		Cve2026112632 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112632"`
		Cve2026112633 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112633"`
		Cve2026112634 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112634"`
		Cve2026112636 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112636"`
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
		Cve2026112639 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112639"`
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
		Cve2026112641 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112641"`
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
		Cve2026112644 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112644"`
		Cve2026112645 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112645"`
		Cve2026112647 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112647"`
		Cve2026112648 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112648"`
		Cve2026112649 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112649"`
		Cve2026112650 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112650"`
		Cve2026112651 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112651"`
		Cve2026112652 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112652"`
		Cve2026112653 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112653"`
		Cve2026112654 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112654"`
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
		Cve2026112658 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112658"`
		Cve2026112659 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112659"`
		Cve2026112660 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112660"`
		Cve2026112661 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112661"`
		Cve2026112663 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112663"`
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
		Cve2026112667 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112667"`
		Cve2026112668 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112668"`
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
		Cve2026112670 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112670"`
		Cve2026112671 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112671"`
		Cve2026112672 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112672"`
		Cve2026112673 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112673"`
		Cve2026112674 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112674"`
		Cve2026112675 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112675"`
		Cve2026112676 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112676"`
		Cve2026112677 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112677"`
		Cve2026112678 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112678"`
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
		Cve2026112680 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112680"`
		Cve2026112682 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112682"`
		Cve2026112683 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112683"`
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
		Cve2026112688 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112688"`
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
		Cve2026112690 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112690"`
		Cve2026112693 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112693"`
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
		Cve2026112695 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112695"`
		Cve2026112696 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112696"`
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
		Cve2026112698 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112698"`
		Cve2026112699 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112699"`
		Cve2026112702 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112702"`
		Cve2026112704 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112704"`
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
		Cve2026112708 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-112708"`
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
		Cve2026113884 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113884"`
		Cve2026113885 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113885"`
		Cve2026113887 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113887"`
		Cve2026113888 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113888"`
		Cve2026113889 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113889"`
		Cve2026113890 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113890"`
		Cve2026113891 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113891"`
		Cve2026113892 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113892"`
		Cve2026113893 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113893"`
		Cve2026113894 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113894"`
		Cve2026113896 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113896"`
		Cve2026113897 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113897"`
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
		Cve2026113899 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113899"`
		Cve2026113900 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113900"`
		Cve2026113901 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113901"`
		Cve2026113903 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113903"`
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
		Cve2026113909 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113909"`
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
		Cve2026113911 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113911"`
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
		Cve2026113913 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113913"`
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
		Cve2026113916 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113916"`
		Cve2026113917 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113917"`
		Cve2026113918 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113918"`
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
		Cve2026113921 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113921"`
		Cve2026113923 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113923"`
		Cve2026113925 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113925"`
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
		Cve2026113929 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113929"`
		Cve2026113930 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113930"`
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
		Cve2026113934 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113934"`
		Cve2026113935 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113935"`
		Cve2026113936 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113936"`
		Cve2026113937 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113937"`
		Cve2026113938 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113938"`
		Cve2026113939 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113939"`
		Cve2026113940 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113940"`
		Cve2026113941 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113941"`
		Cve2026113942 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113942"`
		Cve2026113943 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113943"`
		Cve2026113944 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113944"`
		Cve2026113945 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113945"`
		Cve2026113946 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113946"`
		Cve2026113947 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113947"`
		Cve2026113948 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113948"`
		Cve2026113949 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113949"`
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
		Cve2026113952 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113952"`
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
		Cve2026113959 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113959"`
		Cve2026113960 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113960"`
		Cve2026113961 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113961"`
		Cve2026113962 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113962"`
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
		Cve2026113974 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113974"`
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
		Cve2026113980 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113980"`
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
		Cve2026113988 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113988"`
		Cve2026113990 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113990"`
		Cve2026113992 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113992"`
		Cve2026113993 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113993"`
		Cve2026113996 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113996"`
		Cve2026113998 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113998"`
		Cve2026113999 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-113999"`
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
		Cve2026114002 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114002"`
		Cve2026114003 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114003"`
		Cve2026114006 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114006"`
		Cve2026114007 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114007"`
		Cve2026114008 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114008"`
		Cve2026114009 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114009"`
		Cve2026114013 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114013"`
		Cve2026114014 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114014"`
		Cve2026114015 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114015"`
		Cve2026114016 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114016"`
		Cve2026114017 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114017"`
		Cve2026114018 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114018"`
		Cve2026114021 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114021"`
		Cve2026114022 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114022"`
		Cve2026114023 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114023"`
		Cve2026114024 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114024"`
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
		Cve2026114027 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114027"`
		Cve2026114028 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-114028"`
		Cve2026125350 struct {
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
		} `json:"CVE-2026-125350"`
		Cve2026132288 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132288"`
		Cve2026132289 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132289"`
		Cve2026132292 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132292"`
		Cve2026132298 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132298"`
		Cve2026132301 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132301"`
		Cve2026132304 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132304"`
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
		Cve2026132306 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132306"`
		Cve2026132307 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132307"`
		Cve2026132308 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132308"`
		Cve2026132309 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132309"`
		Cve2026132312 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132312"`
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
		Cve2026132316 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132316"`
		Cve2026132317 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132317"`
		Cve2026132318 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132318"`
		Cve2026132320 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132320"`
		Cve2026132322 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132322"`
		Cve2026132323 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132323"`
		Cve2026132324 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132324"`
		Cve2026132325 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132325"`
		Cve2026132327 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132327"`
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
		Cve2026132331 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132331"`
		Cve2026132332 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132332"`
		Cve2026132333 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132333"`
		Cve2026132334 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132334"`
		Cve2026132335 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132335"`
		Cve2026132336 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132336"`
		Cve2026132337 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132337"`
		Cve2026132338 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132338"`
		Cve2026132339 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132339"`
		Cve2026132342 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132342"`
		Cve2026132343 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132343"`
		Cve2026132344 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132344"`
		Cve2026132346 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132346"`
		Cve2026132348 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132348"`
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
		Cve2026132352 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132352"`
		Cve2026132353 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132353"`
		Cve2026132354 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132354"`
		Cve2026132355 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132355"`
		Cve2026132356 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132356"`
		Cve2026132357 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132357"`
		Cve2026132358 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132358"`
		Cve2026132360 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132360"`
		Cve2026132361 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132361"`
		Cve2026132362 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132362"`
		Cve2026132364 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132364"`
		Cve2026132365 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132365"`
		Cve2026132366 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132366"`
		Cve2026132367 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132367"`
		Cve2026132368 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132368"`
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
		Cve2026132370 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132370"`
		Cve2026132374 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132374"`
		Cve2026132375 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132375"`
		Cve2026132382 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132382"`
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
		Cve2026132387 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132387"`
		Cve2026132399 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132399"`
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
		Cve2026132404 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132404"`
		Cve2026132405 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132405"`
		Cve2026132406 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132406"`
		Cve2026132407 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132407"`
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
		Cve2026132410 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132410"`
		Cve2026132411 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132411"`
		Cve2026132412 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132412"`
		Cve2026132414 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132414"`
		Cve2026132415 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132415"`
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
		Cve2026132420 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132420"`
		Cve2026132421 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132421"`
		Cve2026132424 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132424"`
		Cve2026132426 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132426"`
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
		Cve2026132429 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132429"`
		Cve2026132430 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132430"`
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
		Cve2026132436 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132436"`
		Cve2026132437 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132437"`
		Cve2026132438 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132438"`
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
		Cve2026132443 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132443"`
		Cve2026132444 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132444"`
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
		Cve2026132448 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132448"`
		Cve2026132450 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132450"`
		Cve2026132452 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132452"`
		Cve2026132453 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132453"`
		Cve2026132454 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132454"`
		Cve2026132456 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132456"`
		Cve2026132457 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132457"`
		Cve2026132458 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132458"`
		Cve2026132459 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132459"`
		Cve2026132460 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132460"`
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
		Cve2026132464 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132464"`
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
		Cve2026132466 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132466"`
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
		Cve2026132471 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132471"`
		Cve2026132473 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132473"`
		Cve2026132474 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132474"`
		Cve2026132475 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132475"`
		Cve2026132477 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132477"`
		Cve2026132480 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132480"`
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
		Cve2026132484 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132484"`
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
		Cve2026132486 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132486"`
		Cve2026132487 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132487"`
		Cve2026132488 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132488"`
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
		Cve2026132491 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132491"`
		Cve2026132508 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132508"`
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
		Cve2026132510 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132510"`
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
		Cve2026132513 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132513"`
		Cve2026132514 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132514"`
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
		Cve2026132517 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132517"`
		Cve2026132518 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132518"`
		Cve2026132519 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132519"`
		Cve2026132520 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132520"`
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
		Cve2026132522 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132522"`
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
		Cve2026132525 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132525"`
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
		Cve2026132527 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132527"`
		Cve2026132528 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132528"`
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
		Cve2026132533 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132533"`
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
		Cve2026132539 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132539"`
		Cve2026132542 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132542"`
		Cve2026132543 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132543"`
		Cve2026132544 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132544"`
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
		Cve2026132551 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132551"`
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
		Cve2026132554 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132554"`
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
		Cve2026132556 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-132556"`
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
		Cve2026145375 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145375"`
		Cve2026145376 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145376"`
		Cve2026145377 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145377"`
		Cve2026145378 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145378"`
		Cve2026145379 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145379"`
		Cve2026145380 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145380"`
		Cve2026145381 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145381"`
		Cve2026145383 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145383"`
		Cve2026145385 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145385"`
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
		Cve2026145387 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145387"`
		Cve2026145389 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145389"`
		Cve2026145390 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145390"`
		Cve2026145391 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145391"`
		Cve2026145392 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145392"`
		Cve2026145393 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145393"`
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
		Cve2026145397 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145397"`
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
		Cve2026145404 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145404"`
		Cve2026145405 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145405"`
		Cve2026145406 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145406"`
		Cve2026145407 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145407"`
		Cve2026145409 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145409"`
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
		Cve2026145411 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145411"`
		Cve2026145412 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145412"`
		Cve2026145415 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145415"`
		Cve2026145416 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145416"`
		Cve2026145417 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145417"`
		Cve2026145419 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145419"`
		Cve2026145420 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145420"`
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
		Cve2026145442 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-145442"`
		Cve202620648 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-20648"`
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
		Cve202620683 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-20683"`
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
		Cve202628850 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-28850"`
		Cve202628853 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-28853"`
		Cve202628854 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-28854"`
		Cve202628864 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-28864"`
		Cve202628899 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-28899"`
		Cve202628930 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-28930"`
		Cve202628934 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-28934"`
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
		Cve202628937 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-28937"`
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
		Cve202634979 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-34979"`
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
		Cve202643677 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43677"`
		Cve202643683 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43683"`
		Cve202643684 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43684"`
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
		Cve202643688 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43688"`
		Cve202643689 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43689"`
		Cve202643690 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43690"`
		Cve202643691 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43691"`
		Cve202643692 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43692"`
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
		Cve202643696 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43696"`
		Cve202643697 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43697"`
		Cve202643698 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43698"`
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
		Cve202643719 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43719"`
		Cve202643736 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43736"`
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
		Cve202643738 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43738"`
		Cve202643741 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43741"`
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
		Cve202643760 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43760"`
		Cve202643761 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43761"`
		Cve202643763 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43763"`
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
		Cve202643786 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43786"`
		Cve202643787 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43787"`
		Cve202643788 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43788"`
		Cve202643789 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43789"`
		Cve202643790 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43790"`
		Cve202643791 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43791"`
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
		Cve202643795 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-43795"`
		Cve202664706 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64706"`
		Cve202664712 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64712"`
		Cve202664714 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64714"`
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
		Cve202664750 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64750"`
		Cve202664752 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64752"`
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
		Cve202664756 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64756"`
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
		Cve202664759 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64759"`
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
		Cve202664767 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64767"`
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
		Cve202664779 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64779"`
		Cve202664780 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64780"`
		Cve202664781 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64781"`
		Cve202664782 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64782"`
		Cve202664784 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64784"`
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
		Cve202664788 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64788"`
		Cve202664789 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64789"`
		Cve202664790 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-64790"`
		Cve202665327 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65327"`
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
		Cve202665331 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65331"`
		Cve202665332 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65332"`
		Cve202665333 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65333"`
		Cve202665334 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65334"`
		Cve202665335 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65335"`
		Cve202665336 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65336"`
		Cve202665337 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65337"`
		Cve202665338 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65338"`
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
		Cve202665340 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65340"`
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
		Cve202665342 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65342"`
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
		Cve202665345 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65345"`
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
		Cve202665348 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65348"`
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
		Cve202665351 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65351"`
		Cve202665354 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65354"`
		Cve202665356 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65356"`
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
		Cve202665361 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65361"`
		Cve202665362 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65362"`
		Cve202665363 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65363"`
		Cve202665364 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65364"`
		Cve202665365 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65365"`
		Cve202665368 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65368"`
		Cve202665369 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65369"`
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
		Cve202665372 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65372"`
		Cve202665373 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65373"`
		Cve202665374 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65374"`
		Cve202665375 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65375"`
		Cve202665376 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65376"`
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
		Cve202665378 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65378"`
		Cve202665379 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65379"`
		Cve202665380 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65380"`
		Cve202665381 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65381"`
		Cve202665382 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65382"`
		Cve202665383 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65383"`
		Cve202665384 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65384"`
		Cve202665386 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65386"`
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
		Cve202665392 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65392"`
		Cve202665393 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65393"`
		Cve202665394 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65394"`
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
		Cve202665396 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65396"`
		Cve202665397 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65397"`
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
		Cve202665399 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65399"`
		Cve202665400 struct {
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
		} `json:"CVE-2026-65400"`
		Cve202665401 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65401"`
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
		Cve202665403 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65403"`
		Cve202665404 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65404"`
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
		Cve202665408 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65408"`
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
		Cve202665412 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65412"`
		Cve202665413 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-65413"`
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
		Cve202684489 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84489"`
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
		Cve202684494 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84494"`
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
		Cve202684496 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84496"`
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
		Cve202684498 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84498"`
		Cve202684505 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84505"`
		Cve202684506 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84506"`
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
		Cve202684508 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84508"`
		Cve202684509 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84509"`
		Cve202684510 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84510"`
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
		Cve202684512 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84512"`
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
		Cve202684514 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84514"`
		Cve202684515 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84515"`
		Cve202684516 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84516"`
		Cve202684517 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84517"`
		Cve202684518 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84518"`
		Cve202684519 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84519"`
		Cve202684520 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84520"`
		Cve202684521 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84521"`
		Cve202684522 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84522"`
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
		Cve202684525 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84525"`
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
		Cve202684528 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84528"`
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
		Cve202684531 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84531"`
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
		Cve202684534 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84534"`
		Cve202684535 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84535"`
		Cve202684536 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84536"`
		Cve202684537 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84537"`
		Cve202684538 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84538"`
		Cve202684539 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84539"`
		Cve202684540 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84540"`
		Cve202684541 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84541"`
		Cve202684542 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84542"`
		Cve202684543 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84543"`
		Cve202684544 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84544"`
		Cve202684545 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84545"`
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
		Cve202684547 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84547"`
		Cve202684548 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84548"`
		Cve202684549 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84549"`
		Cve202684550 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84550"`
		Cve202684551 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84551"`
		Cve202684552 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84552"`
		Cve202684553 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84553"`
		Cve202684554 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84554"`
		Cve202684555 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84555"`
		Cve202684556 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84556"`
		Cve202684557 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84557"`
		Cve202684558 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84558"`
		Cve202684559 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84559"`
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
		Cve202684563 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84563"`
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
		Cve202684565 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84565"`
		Cve202684566 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84566"`
		Cve202684567 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84567"`
		Cve202684568 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84568"`
		Cve202684569 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84569"`
		Cve202684570 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84570"`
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
		Cve202684572 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84572"`
		Cve202684573 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84573"`
		Cve202684574 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84574"`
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
		Cve202684576 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84576"`
		Cve202684577 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84577"`
		Cve202684578 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84578"`
		Cve202684579 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84579"`
		Cve202684580 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84580"`
		Cve202684581 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84581"`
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
		Cve202684584 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84584"`
		Cve202684585 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84585"`
		Cve202684586 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84586"`
		Cve202684587 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84587"`
		Cve202684588 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84588"`
		Cve202684589 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84589"`
		Cve202684590 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84590"`
		Cve202684595 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84595"`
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
		Cve202684601 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84601"`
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
		Cve202684604 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84604"`
		Cve202684606 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84606"`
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
		Cve202684608 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84608"`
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
		Cve202684610 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84610"`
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
		Cve202684618 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84618"`
		Cve202684619 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84619"`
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
		Cve202684621 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84621"`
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
		Cve202684624 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84624"`
		Cve202684625 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84625"`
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
		Cve202684627 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84627"`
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
		Cve202684631 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84631"`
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
		Cve202684633 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84633"`
		Cve202684634 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-84634"`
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
		Cve202686868 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86868"`
		Cve202686869 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86869"`
		Cve202686870 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86870"`
		Cve202686871 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86871"`
		Cve202686876 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86876"`
		Cve202686877 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86877"`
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
		Cve202686889 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86889"`
		Cve202686891 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86891"`
		Cve202686894 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86894"`
		Cve202686896 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86896"`
		Cve202686897 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86897"`
		Cve202686898 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86898"`
		Cve202686900 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86900"`
		Cve202686901 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86901"`
		Cve202686902 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86902"`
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
		Cve202686905 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86905"`
		Cve202686907 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86907"`
		Cve202686909 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86909"`
		Cve202686910 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86910"`
		Cve202686911 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86911"`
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
		Cve202686914 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86914"`
		Cve202686915 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86915"`
		Cve202686916 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86916"`
		Cve202686917 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86917"`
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
		Cve202686919 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86919"`
		Cve202686920 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86920"`
		Cve202686921 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86921"`
		Cve202686922 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86922"`
		Cve202686923 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86923"`
		Cve202686924 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86924"`
		Cve202686925 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86925"`
		Cve202686928 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86928"`
		Cve202686929 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86929"`
		Cve202686931 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86931"`
		Cve202686932 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86932"`
		Cve202686933 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86933"`
		Cve202686935 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86935"`
		Cve202686936 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86936"`
		Cve202686937 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86937"`
		Cve202686939 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86939"`
		Cve202686940 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86940"`
		Cve202686941 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86941"`
		Cve202686942 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86942"`
		Cve202686943 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86943"`
		Cve202686944 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86944"`
		Cve202686945 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86945"`
		Cve202686946 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86946"`
		Cve202686950 struct {
			Apple struct {
				Advisory           string `json:"Advisory"`
				AvailableFor       string `json:"AvailableFor"`
				Component          string `json:"Component"`
				Description        string `json:"Description"`
				ExploitedStatement string `json:"ExploitedStatement"`
				Impact             string `json:"Impact"`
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
		} `json:"CVE-2026-86950"`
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
		Cve202686958 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86958"`
		Cve202686959 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86959"`
		Cve202686961 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86961"`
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
		Cve202686966 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86966"`
		Cve202686968 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86968"`
		Cve202686969 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86969"`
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
		Cve202686971 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86971"`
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
		Cve202686973 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86973"`
		Cve202686974 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86974"`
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
		Cve202686976 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86976"`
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
		Cve202686979 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86979"`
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
		Cve202686981 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86981"`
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
		Cve202686984 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86984"`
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
		Cve202686986 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86986"`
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
		Cve202686990 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86990"`
		Cve202686991 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86991"`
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
		J132Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J132AP"`
		J137Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J137AP"`
		J140Aap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J140AAP"`
		J140Kap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J140KAP"`
		J152Fap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J152FAP"`
		J160Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J160AP"`
		J174Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J174AP"`
		J180DAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J180dAP"`
		J185Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J185AP"`
		J185Fap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J185FAP"`
		J213Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J213AP"`
		J214Kap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J214KAP"`
		J215Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J215AP"`
		J223Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J223AP"`
		J230Kap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J230KAP"`
		J274Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J274AP"`
		J293Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J293AP"`
		J313Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J313AP"`
		J314CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J314cAP"`
		J314SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J314sAP"`
		J316CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J316cAP"`
		J316SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J316sAP"`
		J375CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J375cAP"`
		J375DAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J375dAP"`
		J413Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J413AP"`
		J414CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J414cAP"`
		J414SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J414sAP"`
		J415Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J415AP"`
		J416CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J416cAP"`
		J416SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J416sAP"`
		J433Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J433AP"`
		J434Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J434AP"`
		J456Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J456AP"`
		J457Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J457AP"`
		J473Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J473AP"`
		J474SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J474sAP"`
		J475CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J475cAP"`
		J475DAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J475dAP"`
		J493Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J493AP"`
		J504Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J504AP"`
		J514CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J514cAP"`
		J514MAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J514mAP"`
		J514SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J514sAP"`
		J516CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J516cAP"`
		J516MAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J516mAP"`
		J516SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J516sAP"`
		J575CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J575cAP"`
		J575DAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J575dAP"`
		J604Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J604AP"`
		J613Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J613AP"`
		J614CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J614cAP"`
		J614SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J614sAP"`
		J615Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J615AP"`
		J616CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J616cAP"`
		J616SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J616sAP"`
		J623Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J623AP"`
		J624Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J624AP"`
		J680Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J680AP"`
		J700Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J700AP"`
		J704Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J704AP"`
		J713Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J713AP"`
		J714CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J714cAP"`
		J714SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J714sAP"`
		J715Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J715AP"`
		J716CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J716cAP"`
		J716SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J716sAP"`
		J773GAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J773gAP"`
		J773SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J773sAP"`
		J775CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J775cAP"`
		J775DAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J775dAP"`
		J780Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J780AP"`
		J804Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J804AP"`
		J813Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J813AP"`
		J815Ap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J815AP"`
		J833CtAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J833ctAP"`
		J873GAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J873gAP"`
		J873SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"J873sAP"`
		K114CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"K114cAP"`
		K114SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"K114sAP"`
		K116CAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"K116cAP"`
		K116SAp struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"K116sAP"`
		Mac06f11f11946d27c5 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-06F11F11946D27C5"`
		Mac06f11fd93f0323c5 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-06F11FD93F0323C5"`
		Mac1e7e29ad0135f9bc struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-1E7E29AD0135F9BC"`
		Mac35c5e08120c7eeaf struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-35C5E08120C7EEAF"`
		Mac473d31eabeb93f9b struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-473D31EABEB93F9B"`
		Mac4b682c642b45593e struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-4B682C642B45593E"`
		Mac551b86e5744e2388 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-551B86E5744E2388"`
		Mac63001698e7a34814 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-63001698E7A34814"`
		Mac65ce76090165799a struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-65CE76090165799A"`
		Mac66e35819ee2d0d05 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-66E35819EE2D0D05"`
		Mac77f17d7da9285301 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-77F17D7DA9285301"`
		Mac937a206f2ee63c01 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-937A206F2EE63C01"`
		Mac937cb26e2e02bb01 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-937CB26E2E02BB01"`
		Mac9ae82516c7c6b903 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-9AE82516C7C6B903"`
		Mac9f18e312c5c2bf0b struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-9F18E312C5C2BF0B"`
		MacA369ddc4e67f1c45 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-A369DDC4E67F1C45"`
		MacA5c67f76ed83108c struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-A5C67F76ED83108C"`
		MacAa95b1ddab278b95 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-AA95B1DDAB278B95"`
		MacB4831cebd52a0c4c struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-B4831CEBD52A0C4C"`
		MacB809c3757da9bb8d struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-B809C3757DA9BB8D"`
		MacBe088af8c5eb4fa2 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-BE088AF8C5EB4FA2"`
		MacCad6701f7cea0921 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-CAD6701F7CEA0921"`
		MacDb15bd556843c820 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-DB15BD556843C820"`
		MacE43c1c25d4880ad6 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-E43C1C25D4880AD6"`
		MacEe2ebd4b90b839a8 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-EE2EBD4B90B839A8"`
		MacF60deb81ff30acf6 struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-F60DEB81FF30ACF6"`
		MacFfe5ef870d7ba81a struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"Mac-FFE5EF870D7BA81A"`
		Vma2Macosap struct {
			DeviceID      string `json:"DeviceID"`
			MarketingName string `json:"MarketingName"`
		} `json:"VMA2MACOSAP"`
		VmmX86_64 struct {
			MarketingName string `json:"MarketingName"`
		} `json:"VMM-x86_64"`
	} `json:"Devices"`
	InstallationApps struct {
		AllPreviousUma []struct {
			AppleSlug   string    `json:"AppleSlug"`
			Build       string    `json:"Build"`
			PostingDate time.Time `json:"PostingDate"`
			Size        int       `json:"Size"`
			Title       string    `json:"Title"`
			URL         string    `json:"URL"`
			Version     string    `json:"Version"`
		} `json:"AllPreviousUMA"`
		LatestMacIpsw struct {
			MacOsipswAppleSlug string `json:"MacOSIPSWAppleSlug"`
			MacOsipswBuild     string `json:"MacOSIPSWBuild"`
			MacOsipswurl       string `json:"MacOSIPSWURL"`
			MacOsipswVersion   string `json:"MacOSIPSWVersion"`
		} `json:"LatestMacIPSW"`
		LatestUma struct {
			AppleSlug   string    `json:"AppleSlug"`
			Build       string    `json:"Build"`
			PostingDate time.Time `json:"PostingDate"`
			Size        int       `json:"Size"`
			Title       string    `json:"Title"`
			URL         string    `json:"URL"`
			Version     string    `json:"Version"`
		} `json:"LatestUMA"`
	} `json:"InstallationApps"`
	LastCheck time.Time `json:"LastCheck"`
	Models    struct {
		VmmX86_64 struct {
			MarketingName string   `json:"MarketingName"`
			OSVersions    []int    `json:"OSVersions"`
			SupportedOS   []string `json:"SupportedOS"`
		} `json:"VMM-x86_64"`
		// "Mac13,1" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac13,2" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac14,10" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac14,12" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac14,13" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac14,14" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac14,15" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac14,2" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac14,3" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac14,5" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac14,6" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac14,7" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac14,8" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac14,9" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac15,10" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac15,11" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac15,12" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac15,13" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac15,14" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac15,3" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac15,4" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac15,5" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac15,6" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac15,7" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac15,8" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac15,9" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac16,1" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac16,10" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac16,11" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac16,12" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac16,13" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac16,2" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac16,3" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac16,5" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac16,6" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac16,7" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac16,8" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac16,9" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,10" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,11" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,12" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,13" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,14" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,15" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,16" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,2" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,3" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,4" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,5" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,6" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,7" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,8" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac17,9" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac18,1" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac18,2" cannot be unmarshalled into a struct field by encoding/json.
		// "Mac18,5" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBook10,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBook9,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookAir10,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookAir7,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookAir7,2" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookAir8,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookAir8,2" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookAir9,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro11,4" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro11,5" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro12,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro13,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro13,2" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro13,3" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro14,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro14,2" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro14,3" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro15,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro15,2" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro15,3" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro15,4" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro16,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro16,2" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro16,3" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro16,4" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro17,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro18,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro18,2" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro18,3" cannot be unmarshalled into a struct field by encoding/json.
		// "MacBookPro18,4" cannot be unmarshalled into a struct field by encoding/json.
		// "MacPro6,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacPro7,1" cannot be unmarshalled into a struct field by encoding/json.
		// "MacPro7,1-Rack" cannot be unmarshalled into a struct field by encoding/json.
		// "Macmini7,1" cannot be unmarshalled into a struct field by encoding/json.
		// "Macmini8,1" cannot be unmarshalled into a struct field by encoding/json.
		// "Macmini9,1" cannot be unmarshalled into a struct field by encoding/json.
		// "VirtualMac2,1" cannot be unmarshalled into a struct field by encoding/json.
		// "iMac16,1" cannot be unmarshalled into a struct field by encoding/json.
		// "iMac16,2" cannot be unmarshalled into a struct field by encoding/json.
		// "iMac17,1" cannot be unmarshalled into a struct field by encoding/json.
		// "iMac18,1" cannot be unmarshalled into a struct field by encoding/json.
		// "iMac18,2" cannot be unmarshalled into a struct field by encoding/json.
		// "iMac18,3" cannot be unmarshalled into a struct field by encoding/json.
		// "iMac19,1" cannot be unmarshalled into a struct field by encoding/json.
		// "iMac19,2" cannot be unmarshalled into a struct field by encoding/json.
		// "iMac20,1" cannot be unmarshalled into a struct field by encoding/json.
		// "iMac20,2" cannot be unmarshalled into a struct field by encoding/json.
		// "iMac21,1" cannot be unmarshalled into a struct field by encoding/json.
		// "iMac21,2" cannot be unmarshalled into a struct field by encoding/json.
		// "iMacPro1,1" cannot be unmarshalled into a struct field by encoding/json.
	} `json:"Models"`
	OSVersions []struct {
		Latest struct {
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
			Builds    []struct {
				Build            string   `json:"Build"`
				SupportedDevices []string `json:"SupportedDevices"`
			} `json:"Builds"`
			CvEs struct {
				Cve202352356 *struct{} `json:"CVE-2023-52356,omitempty"`
				Cve20236277  *struct{} `json:"CVE-2023-6277,omitempty"`
				Cve20242004  *struct{} `json:"CVE-2024-2004,omitempty"`
				Cve202423261 *struct{} `json:"CVE-2024-23261,omitempty"`
				Cve202423296 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2024-23296,omitempty"`
				Cve20242379  *struct{} `json:"CVE-2024-2379,omitempty"`
				Cve20242398  *struct{} `json:"CVE-2024-2398,omitempty"`
				Cve20242466  *struct{} `json:"CVE-2024-2466,omitempty"`
				Cve202427826 *struct{} `json:"CVE-2024-27826,omitempty"`
				Cve202427873 *struct{} `json:"CVE-2024-27873,omitempty"`
				Cve202427877 *struct{} `json:"CVE-2024-27877,omitempty"`
				Cve202427881 *struct{} `json:"CVE-2024-27881,omitempty"`
				Cve202427882 *struct{} `json:"CVE-2024-27882,omitempty"`
				Cve202427883 *struct{} `json:"CVE-2024-27883,omitempty"`
				Cve202440774 *struct{} `json:"CVE-2024-40774,omitempty"`
				Cve202440775 *struct{} `json:"CVE-2024-40775,omitempty"`
				Cve202440781 *struct{} `json:"CVE-2024-40781,omitempty"`
				Cve202440783 *struct{} `json:"CVE-2024-40783,omitempty"`
				Cve202440787 *struct{} `json:"CVE-2024-40787,omitempty"`
				Cve202440788 *struct{} `json:"CVE-2024-40788,omitempty"`
				Cve202440793 *struct{} `json:"CVE-2024-40793,omitempty"`
				Cve202440796 *struct{} `json:"CVE-2024-40796,omitempty"`
				Cve202440798 *struct{} `json:"CVE-2024-40798,omitempty"`
				Cve202440799 *struct{} `json:"CVE-2024-40799,omitempty"`
				Cve202440800 *struct{} `json:"CVE-2024-40800,omitempty"`
				Cve202440802 *struct{} `json:"CVE-2024-40802,omitempty"`
				Cve202440803 *struct{} `json:"CVE-2024-40803,omitempty"`
				Cve202440806 *struct{} `json:"CVE-2024-40806,omitempty"`
				Cve202440807 *struct{} `json:"CVE-2024-40807,omitempty"`
				Cve202440809 *struct{} `json:"CVE-2024-40809,omitempty"`
				Cve202440812 *struct{} `json:"CVE-2024-40812,omitempty"`
				Cve202440816 *struct{} `json:"CVE-2024-40816,omitempty"`
				Cve202440817 *struct{} `json:"CVE-2024-40817,omitempty"`
				Cve202440821 *struct{} `json:"CVE-2024-40821,omitempty"`
				Cve202440823 *struct{} `json:"CVE-2024-40823,omitempty"`
				Cve202440827 *struct{} `json:"CVE-2024-40827,omitempty"`
				Cve202440828 *struct{} `json:"CVE-2024-40828,omitempty"`
				Cve202440833 *struct{} `json:"CVE-2024-40833,omitempty"`
				Cve202440834 *struct{} `json:"CVE-2024-40834,omitempty"`
				Cve202440835 *struct{} `json:"CVE-2024-40835,omitempty"`
				Cve202444205 *struct{} `json:"CVE-2024-44205,omitempty"`
				Cve20246387  *struct{} `json:"CVE-2024-6387,omitempty"`
				Cve202543300 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2025-43300,omitempty"`
				Cve2026112411 *struct{} `json:"CVE-2026-112411,omitempty"`
				Cve2026112412 *struct{} `json:"CVE-2026-112412,omitempty"`
				Cve2026112419 *struct{} `json:"CVE-2026-112419,omitempty"`
				Cve2026112420 *struct{} `json:"CVE-2026-112420,omitempty"`
				Cve2026112422 *struct{} `json:"CVE-2026-112422,omitempty"`
				Cve2026112431 *struct{} `json:"CVE-2026-112431,omitempty"`
				Cve2026112435 *struct{} `json:"CVE-2026-112435,omitempty"`
				Cve2026112436 *struct{} `json:"CVE-2026-112436,omitempty"`
				Cve2026112439 *struct{} `json:"CVE-2026-112439,omitempty"`
				Cve2026112445 *struct{} `json:"CVE-2026-112445,omitempty"`
				Cve2026112450 *struct{} `json:"CVE-2026-112450,omitempty"`
				Cve2026112452 *struct{} `json:"CVE-2026-112452,omitempty"`
				Cve2026112458 *struct{} `json:"CVE-2026-112458,omitempty"`
				Cve2026112460 *struct{} `json:"CVE-2026-112460,omitempty"`
				Cve2026112461 *struct{} `json:"CVE-2026-112461,omitempty"`
				Cve2026112463 *struct{} `json:"CVE-2026-112463,omitempty"`
				Cve2026112489 *struct{} `json:"CVE-2026-112489,omitempty"`
				Cve2026112490 *struct{} `json:"CVE-2026-112490,omitempty"`
				Cve2026112509 *struct{} `json:"CVE-2026-112509,omitempty"`
				Cve2026112527 *struct{} `json:"CVE-2026-112527,omitempty"`
				Cve2026112528 *struct{} `json:"CVE-2026-112528,omitempty"`
				Cve2026112549 *struct{} `json:"CVE-2026-112549,omitempty"`
				Cve2026112573 *struct{} `json:"CVE-2026-112573,omitempty"`
				Cve2026112574 *struct{} `json:"CVE-2026-112574,omitempty"`
				Cve2026112578 *struct{} `json:"CVE-2026-112578,omitempty"`
				Cve2026112579 *struct{} `json:"CVE-2026-112579,omitempty"`
				Cve2026112580 *struct{} `json:"CVE-2026-112580,omitempty"`
				Cve2026112581 *struct{} `json:"CVE-2026-112581,omitempty"`
				Cve2026112583 *struct{} `json:"CVE-2026-112583,omitempty"`
				Cve2026112584 *struct{} `json:"CVE-2026-112584,omitempty"`
				Cve2026112586 *struct{} `json:"CVE-2026-112586,omitempty"`
				Cve2026112587 *struct{} `json:"CVE-2026-112587,omitempty"`
				Cve2026112588 *struct{} `json:"CVE-2026-112588,omitempty"`
				Cve2026112589 *struct{} `json:"CVE-2026-112589,omitempty"`
				Cve2026112590 *struct{} `json:"CVE-2026-112590,omitempty"`
				Cve2026112591 *struct{} `json:"CVE-2026-112591,omitempty"`
				Cve2026112592 *struct{} `json:"CVE-2026-112592,omitempty"`
				Cve2026112597 *struct{} `json:"CVE-2026-112597,omitempty"`
				Cve2026112631 *struct{} `json:"CVE-2026-112631,omitempty"`
				Cve2026112636 *struct{} `json:"CVE-2026-112636,omitempty"`
				Cve2026112641 *struct{} `json:"CVE-2026-112641,omitempty"`
				Cve2026112644 *struct{} `json:"CVE-2026-112644,omitempty"`
				Cve2026112645 *struct{} `json:"CVE-2026-112645,omitempty"`
				Cve2026112648 *struct{} `json:"CVE-2026-112648,omitempty"`
				Cve2026112649 *struct{} `json:"CVE-2026-112649,omitempty"`
				Cve2026112650 *struct{} `json:"CVE-2026-112650,omitempty"`
				Cve2026112657 *struct{} `json:"CVE-2026-112657,omitempty"`
				Cve2026112661 *struct{} `json:"CVE-2026-112661,omitempty"`
				Cve2026112663 *struct{} `json:"CVE-2026-112663,omitempty"`
				Cve2026112664 *struct{} `json:"CVE-2026-112664,omitempty"`
				Cve2026112667 *struct{} `json:"CVE-2026-112667,omitempty"`
				Cve2026112674 *struct{} `json:"CVE-2026-112674,omitempty"`
				Cve2026112694 *struct{} `json:"CVE-2026-112694,omitempty"`
				Cve2026113882 *struct{} `json:"CVE-2026-113882,omitempty"`
				Cve2026113884 *struct{} `json:"CVE-2026-113884,omitempty"`
				Cve2026113885 *struct{} `json:"CVE-2026-113885,omitempty"`
				Cve2026113887 *struct{} `json:"CVE-2026-113887,omitempty"`
				Cve2026113888 *struct{} `json:"CVE-2026-113888,omitempty"`
				Cve2026113889 *struct{} `json:"CVE-2026-113889,omitempty"`
				Cve2026113890 *struct{} `json:"CVE-2026-113890,omitempty"`
				Cve2026113891 *struct{} `json:"CVE-2026-113891,omitempty"`
				Cve2026113892 *struct{} `json:"CVE-2026-113892,omitempty"`
				Cve2026113893 *struct{} `json:"CVE-2026-113893,omitempty"`
				Cve2026113894 *struct{} `json:"CVE-2026-113894,omitempty"`
				Cve2026113916 *struct{} `json:"CVE-2026-113916,omitempty"`
				Cve2026113917 *struct{} `json:"CVE-2026-113917,omitempty"`
				Cve2026113918 *struct{} `json:"CVE-2026-113918,omitempty"`
				Cve2026113920 *struct{} `json:"CVE-2026-113920,omitempty"`
				Cve2026113921 *struct{} `json:"CVE-2026-113921,omitempty"`
				Cve2026113923 *struct{} `json:"CVE-2026-113923,omitempty"`
				Cve2026113925 *struct{} `json:"CVE-2026-113925,omitempty"`
				Cve2026113926 *struct{} `json:"CVE-2026-113926,omitempty"`
				Cve2026113927 *struct{} `json:"CVE-2026-113927,omitempty"`
				Cve2026113928 *struct{} `json:"CVE-2026-113928,omitempty"`
				Cve2026113929 *struct{} `json:"CVE-2026-113929,omitempty"`
				Cve2026113930 *struct{} `json:"CVE-2026-113930,omitempty"`
				Cve2026113931 *struct{} `json:"CVE-2026-113931,omitempty"`
				Cve2026113959 *struct{} `json:"CVE-2026-113959,omitempty"`
				Cve2026113962 *struct{} `json:"CVE-2026-113962,omitempty"`
				Cve2026113973 *struct{} `json:"CVE-2026-113973,omitempty"`
				Cve2026113974 *struct{} `json:"CVE-2026-113974,omitempty"`
				Cve2026113975 *struct{} `json:"CVE-2026-113975,omitempty"`
				Cve2026113977 *struct{} `json:"CVE-2026-113977,omitempty"`
				Cve2026113980 *struct{} `json:"CVE-2026-113980,omitempty"`
				Cve2026113988 *struct{} `json:"CVE-2026-113988,omitempty"`
				Cve2026113990 *struct{} `json:"CVE-2026-113990,omitempty"`
				Cve2026113992 *struct{} `json:"CVE-2026-113992,omitempty"`
				Cve2026113993 *struct{} `json:"CVE-2026-113993,omitempty"`
				Cve2026113996 *struct{} `json:"CVE-2026-113996,omitempty"`
				Cve2026113998 *struct{} `json:"CVE-2026-113998,omitempty"`
				Cve2026113999 *struct{} `json:"CVE-2026-113999,omitempty"`
				Cve2026114001 *struct{} `json:"CVE-2026-114001,omitempty"`
				Cve2026114002 *struct{} `json:"CVE-2026-114002,omitempty"`
				Cve2026114003 *struct{} `json:"CVE-2026-114003,omitempty"`
				Cve2026114006 *struct{} `json:"CVE-2026-114006,omitempty"`
				Cve2026114007 *struct{} `json:"CVE-2026-114007,omitempty"`
				Cve2026114008 *struct{} `json:"CVE-2026-114008,omitempty"`
				Cve2026114009 *struct{} `json:"CVE-2026-114009,omitempty"`
				Cve2026114013 *struct{} `json:"CVE-2026-114013,omitempty"`
				Cve2026114014 *struct{} `json:"CVE-2026-114014,omitempty"`
				Cve2026114015 *struct{} `json:"CVE-2026-114015,omitempty"`
				Cve2026114016 *struct{} `json:"CVE-2026-114016,omitempty"`
				Cve2026114017 *struct{} `json:"CVE-2026-114017,omitempty"`
				Cve2026114018 *struct{} `json:"CVE-2026-114018,omitempty"`
				Cve2026114024 *struct{} `json:"CVE-2026-114024,omitempty"`
				Cve2026125350 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2026-125350,omitempty"`
				Cve2026132288 *struct{} `json:"CVE-2026-132288,omitempty"`
				Cve2026132289 *struct{} `json:"CVE-2026-132289,omitempty"`
				Cve2026132292 *struct{} `json:"CVE-2026-132292,omitempty"`
				Cve2026132298 *struct{} `json:"CVE-2026-132298,omitempty"`
				Cve2026132301 *struct{} `json:"CVE-2026-132301,omitempty"`
				Cve2026132304 *struct{} `json:"CVE-2026-132304,omitempty"`
				Cve2026132305 *struct{} `json:"CVE-2026-132305,omitempty"`
				Cve2026132306 *struct{} `json:"CVE-2026-132306,omitempty"`
				Cve2026132307 *struct{} `json:"CVE-2026-132307,omitempty"`
				Cve2026132308 *struct{} `json:"CVE-2026-132308,omitempty"`
				Cve2026132309 *struct{} `json:"CVE-2026-132309,omitempty"`
				Cve2026132312 *struct{} `json:"CVE-2026-132312,omitempty"`
				Cve2026132313 *struct{} `json:"CVE-2026-132313,omitempty"`
				Cve2026132314 *struct{} `json:"CVE-2026-132314,omitempty"`
				Cve2026132316 *struct{} `json:"CVE-2026-132316,omitempty"`
				Cve2026132317 *struct{} `json:"CVE-2026-132317,omitempty"`
				Cve2026132318 *struct{} `json:"CVE-2026-132318,omitempty"`
				Cve2026132320 *struct{} `json:"CVE-2026-132320,omitempty"`
				Cve2026132322 *struct{} `json:"CVE-2026-132322,omitempty"`
				Cve2026132323 *struct{} `json:"CVE-2026-132323,omitempty"`
				Cve2026132324 *struct{} `json:"CVE-2026-132324,omitempty"`
				Cve2026132325 *struct{} `json:"CVE-2026-132325,omitempty"`
				Cve2026132327 *struct{} `json:"CVE-2026-132327,omitempty"`
				Cve2026132330 *struct{} `json:"CVE-2026-132330,omitempty"`
				Cve2026132331 *struct{} `json:"CVE-2026-132331,omitempty"`
				Cve2026132332 *struct{} `json:"CVE-2026-132332,omitempty"`
				Cve2026132333 *struct{} `json:"CVE-2026-132333,omitempty"`
				Cve2026132334 *struct{} `json:"CVE-2026-132334,omitempty"`
				Cve2026132335 *struct{} `json:"CVE-2026-132335,omitempty"`
				Cve2026132336 *struct{} `json:"CVE-2026-132336,omitempty"`
				Cve2026132337 *struct{} `json:"CVE-2026-132337,omitempty"`
				Cve2026132338 *struct{} `json:"CVE-2026-132338,omitempty"`
				Cve2026132339 *struct{} `json:"CVE-2026-132339,omitempty"`
				Cve2026132342 *struct{} `json:"CVE-2026-132342,omitempty"`
				Cve2026132343 *struct{} `json:"CVE-2026-132343,omitempty"`
				Cve2026132344 *struct{} `json:"CVE-2026-132344,omitempty"`
				Cve2026132346 *struct{} `json:"CVE-2026-132346,omitempty"`
				Cve2026132348 *struct{} `json:"CVE-2026-132348,omitempty"`
				Cve2026132349 *struct{} `json:"CVE-2026-132349,omitempty"`
				Cve2026132350 *struct{} `json:"CVE-2026-132350,omitempty"`
				Cve2026132352 *struct{} `json:"CVE-2026-132352,omitempty"`
				Cve2026132353 *struct{} `json:"CVE-2026-132353,omitempty"`
				Cve2026132354 *struct{} `json:"CVE-2026-132354,omitempty"`
				Cve2026132355 *struct{} `json:"CVE-2026-132355,omitempty"`
				Cve2026132356 *struct{} `json:"CVE-2026-132356,omitempty"`
				Cve2026132357 *struct{} `json:"CVE-2026-132357,omitempty"`
				Cve2026132358 *struct{} `json:"CVE-2026-132358,omitempty"`
				Cve2026132360 *struct{} `json:"CVE-2026-132360,omitempty"`
				Cve2026132361 *struct{} `json:"CVE-2026-132361,omitempty"`
				Cve2026132362 *struct{} `json:"CVE-2026-132362,omitempty"`
				Cve2026132364 *struct{} `json:"CVE-2026-132364,omitempty"`
				Cve2026132365 *struct{} `json:"CVE-2026-132365,omitempty"`
				Cve2026132366 *struct{} `json:"CVE-2026-132366,omitempty"`
				Cve2026132367 *struct{} `json:"CVE-2026-132367,omitempty"`
				Cve2026132368 *struct{} `json:"CVE-2026-132368,omitempty"`
				Cve2026132369 *struct{} `json:"CVE-2026-132369,omitempty"`
				Cve2026132370 *struct{} `json:"CVE-2026-132370,omitempty"`
				Cve2026132374 *struct{} `json:"CVE-2026-132374,omitempty"`
				Cve2026132375 *struct{} `json:"CVE-2026-132375,omitempty"`
				Cve2026132382 *struct{} `json:"CVE-2026-132382,omitempty"`
				Cve2026132386 *struct{} `json:"CVE-2026-132386,omitempty"`
				Cve2026132387 *struct{} `json:"CVE-2026-132387,omitempty"`
				Cve2026132399 *struct{} `json:"CVE-2026-132399,omitempty"`
				Cve2026132400 *struct{} `json:"CVE-2026-132400,omitempty"`
				Cve2026132401 *struct{} `json:"CVE-2026-132401,omitempty"`
				Cve2026132402 *struct{} `json:"CVE-2026-132402,omitempty"`
				Cve2026132403 *struct{} `json:"CVE-2026-132403,omitempty"`
				Cve2026132404 *struct{} `json:"CVE-2026-132404,omitempty"`
				Cve2026132405 *struct{} `json:"CVE-2026-132405,omitempty"`
				Cve2026132406 *struct{} `json:"CVE-2026-132406,omitempty"`
				Cve2026132407 *struct{} `json:"CVE-2026-132407,omitempty"`
				Cve2026132408 *struct{} `json:"CVE-2026-132408,omitempty"`
				Cve2026132409 *struct{} `json:"CVE-2026-132409,omitempty"`
				Cve2026132410 *struct{} `json:"CVE-2026-132410,omitempty"`
				Cve2026132411 *struct{} `json:"CVE-2026-132411,omitempty"`
				Cve2026132414 *struct{} `json:"CVE-2026-132414,omitempty"`
				Cve2026132415 *struct{} `json:"CVE-2026-132415,omitempty"`
				Cve2026132416 *struct{} `json:"CVE-2026-132416,omitempty"`
				Cve2026132418 *struct{} `json:"CVE-2026-132418,omitempty"`
				Cve2026132420 *struct{} `json:"CVE-2026-132420,omitempty"`
				Cve2026132421 *struct{} `json:"CVE-2026-132421,omitempty"`
				Cve2026132424 *struct{} `json:"CVE-2026-132424,omitempty"`
				Cve2026132426 *struct{} `json:"CVE-2026-132426,omitempty"`
				Cve2026132427 *struct{} `json:"CVE-2026-132427,omitempty"`
				Cve2026132429 *struct{} `json:"CVE-2026-132429,omitempty"`
				Cve2026132430 *struct{} `json:"CVE-2026-132430,omitempty"`
				Cve2026132434 *struct{} `json:"CVE-2026-132434,omitempty"`
				Cve2026132436 *struct{} `json:"CVE-2026-132436,omitempty"`
				Cve2026132437 *struct{} `json:"CVE-2026-132437,omitempty"`
				Cve2026132438 *struct{} `json:"CVE-2026-132438,omitempty"`
				Cve2026132439 *struct{} `json:"CVE-2026-132439,omitempty"`
				Cve2026132441 *struct{} `json:"CVE-2026-132441,omitempty"`
				Cve2026132442 *struct{} `json:"CVE-2026-132442,omitempty"`
				Cve2026132443 *struct{} `json:"CVE-2026-132443,omitempty"`
				Cve2026132444 *struct{} `json:"CVE-2026-132444,omitempty"`
				Cve2026132445 *struct{} `json:"CVE-2026-132445,omitempty"`
				Cve2026132447 *struct{} `json:"CVE-2026-132447,omitempty"`
				Cve2026132448 *struct{} `json:"CVE-2026-132448,omitempty"`
				Cve2026132450 *struct{} `json:"CVE-2026-132450,omitempty"`
				Cve2026132452 *struct{} `json:"CVE-2026-132452,omitempty"`
				Cve2026132453 *struct{} `json:"CVE-2026-132453,omitempty"`
				Cve2026132454 *struct{} `json:"CVE-2026-132454,omitempty"`
				Cve2026132456 *struct{} `json:"CVE-2026-132456,omitempty"`
				Cve2026132457 *struct{} `json:"CVE-2026-132457,omitempty"`
				Cve2026132458 *struct{} `json:"CVE-2026-132458,omitempty"`
				Cve2026132459 *struct{} `json:"CVE-2026-132459,omitempty"`
				Cve2026132460 *struct{} `json:"CVE-2026-132460,omitempty"`
				Cve2026132463 *struct{} `json:"CVE-2026-132463,omitempty"`
				Cve2026132464 *struct{} `json:"CVE-2026-132464,omitempty"`
				Cve2026132465 *struct{} `json:"CVE-2026-132465,omitempty"`
				Cve2026132466 *struct{} `json:"CVE-2026-132466,omitempty"`
				Cve2026132467 *struct{} `json:"CVE-2026-132467,omitempty"`
				Cve2026132470 *struct{} `json:"CVE-2026-132470,omitempty"`
				Cve2026132471 *struct{} `json:"CVE-2026-132471,omitempty"`
				Cve2026132473 *struct{} `json:"CVE-2026-132473,omitempty"`
				Cve2026132474 *struct{} `json:"CVE-2026-132474,omitempty"`
				Cve2026132477 *struct{} `json:"CVE-2026-132477,omitempty"`
				Cve2026132480 *struct{} `json:"CVE-2026-132480,omitempty"`
				Cve2026132483 *struct{} `json:"CVE-2026-132483,omitempty"`
				Cve2026132484 *struct{} `json:"CVE-2026-132484,omitempty"`
				Cve2026132485 *struct{} `json:"CVE-2026-132485,omitempty"`
				Cve2026132486 *struct{} `json:"CVE-2026-132486,omitempty"`
				Cve2026132487 *struct{} `json:"CVE-2026-132487,omitempty"`
				Cve2026132488 *struct{} `json:"CVE-2026-132488,omitempty"`
				Cve2026132490 *struct{} `json:"CVE-2026-132490,omitempty"`
				Cve2026132491 *struct{} `json:"CVE-2026-132491,omitempty"`
				Cve2026132508 *struct{} `json:"CVE-2026-132508,omitempty"`
				Cve2026132509 *struct{} `json:"CVE-2026-132509,omitempty"`
				Cve2026132510 *struct{} `json:"CVE-2026-132510,omitempty"`
				Cve2026132511 *struct{} `json:"CVE-2026-132511,omitempty"`
				Cve2026132512 *struct{} `json:"CVE-2026-132512,omitempty"`
				Cve2026132513 *struct{} `json:"CVE-2026-132513,omitempty"`
				Cve2026132514 *struct{} `json:"CVE-2026-132514,omitempty"`
				Cve2026132515 *struct{} `json:"CVE-2026-132515,omitempty"`
				Cve2026132517 *struct{} `json:"CVE-2026-132517,omitempty"`
				Cve2026132518 *struct{} `json:"CVE-2026-132518,omitempty"`
				Cve2026132519 *struct{} `json:"CVE-2026-132519,omitempty"`
				Cve2026132520 *struct{} `json:"CVE-2026-132520,omitempty"`
				Cve2026132521 *struct{} `json:"CVE-2026-132521,omitempty"`
				Cve2026132522 *struct{} `json:"CVE-2026-132522,omitempty"`
				Cve2026132524 *struct{} `json:"CVE-2026-132524,omitempty"`
				Cve2026132525 *struct{} `json:"CVE-2026-132525,omitempty"`
				Cve2026132526 *struct{} `json:"CVE-2026-132526,omitempty"`
				Cve2026132527 *struct{} `json:"CVE-2026-132527,omitempty"`
				Cve2026132528 *struct{} `json:"CVE-2026-132528,omitempty"`
				Cve2026132530 *struct{} `json:"CVE-2026-132530,omitempty"`
				Cve2026132531 *struct{} `json:"CVE-2026-132531,omitempty"`
				Cve2026132533 *struct{} `json:"CVE-2026-132533,omitempty"`
				Cve2026132534 *struct{} `json:"CVE-2026-132534,omitempty"`
				Cve2026132537 *struct{} `json:"CVE-2026-132537,omitempty"`
				Cve2026132539 *struct{} `json:"CVE-2026-132539,omitempty"`
				Cve2026132542 *struct{} `json:"CVE-2026-132542,omitempty"`
				Cve2026132543 *struct{} `json:"CVE-2026-132543,omitempty"`
				Cve2026132544 *struct{} `json:"CVE-2026-132544,omitempty"`
				Cve2026132546 *struct{} `json:"CVE-2026-132546,omitempty"`
				Cve2026132549 *struct{} `json:"CVE-2026-132549,omitempty"`
				Cve2026132551 *struct{} `json:"CVE-2026-132551,omitempty"`
				Cve2026132552 *struct{} `json:"CVE-2026-132552,omitempty"`
				Cve2026132553 *struct{} `json:"CVE-2026-132553,omitempty"`
				Cve2026132554 *struct{} `json:"CVE-2026-132554,omitempty"`
				Cve2026132555 *struct{} `json:"CVE-2026-132555,omitempty"`
				Cve2026132556 *struct{} `json:"CVE-2026-132556,omitempty"`
				Cve2026132557 *struct{} `json:"CVE-2026-132557,omitempty"`
				Cve2026145375 *struct{} `json:"CVE-2026-145375,omitempty"`
				Cve2026145376 *struct{} `json:"CVE-2026-145376,omitempty"`
				Cve2026145377 *struct{} `json:"CVE-2026-145377,omitempty"`
				Cve2026145378 *struct{} `json:"CVE-2026-145378,omitempty"`
				Cve2026145379 *struct{} `json:"CVE-2026-145379,omitempty"`
				Cve2026145380 *struct{} `json:"CVE-2026-145380,omitempty"`
				Cve2026145381 *struct{} `json:"CVE-2026-145381,omitempty"`
				Cve2026145383 *struct{} `json:"CVE-2026-145383,omitempty"`
				Cve2026145385 *struct{} `json:"CVE-2026-145385,omitempty"`
				Cve2026145386 *struct{} `json:"CVE-2026-145386,omitempty"`
				Cve2026145387 *struct{} `json:"CVE-2026-145387,omitempty"`
				Cve2026145389 *struct{} `json:"CVE-2026-145389,omitempty"`
				Cve2026145390 *struct{} `json:"CVE-2026-145390,omitempty"`
				Cve2026145391 *struct{} `json:"CVE-2026-145391,omitempty"`
				Cve2026145392 *struct{} `json:"CVE-2026-145392,omitempty"`
				Cve2026145393 *struct{} `json:"CVE-2026-145393,omitempty"`
				Cve2026145396 *struct{} `json:"CVE-2026-145396,omitempty"`
				Cve2026145397 *struct{} `json:"CVE-2026-145397,omitempty"`
				Cve2026145398 *struct{} `json:"CVE-2026-145398,omitempty"`
				Cve2026145400 *struct{} `json:"CVE-2026-145400,omitempty"`
				Cve2026145401 *struct{} `json:"CVE-2026-145401,omitempty"`
				Cve2026145402 *struct{} `json:"CVE-2026-145402,omitempty"`
				Cve2026145403 *struct{} `json:"CVE-2026-145403,omitempty"`
				Cve2026145404 *struct{} `json:"CVE-2026-145404,omitempty"`
				Cve2026145405 *struct{} `json:"CVE-2026-145405,omitempty"`
				Cve2026145406 *struct{} `json:"CVE-2026-145406,omitempty"`
				Cve2026145407 *struct{} `json:"CVE-2026-145407,omitempty"`
				Cve2026145409 *struct{} `json:"CVE-2026-145409,omitempty"`
				Cve2026145410 *struct{} `json:"CVE-2026-145410,omitempty"`
				Cve2026145411 *struct{} `json:"CVE-2026-145411,omitempty"`
				Cve2026145412 *struct{} `json:"CVE-2026-145412,omitempty"`
				Cve2026145415 *struct{} `json:"CVE-2026-145415,omitempty"`
				Cve2026145416 *struct{} `json:"CVE-2026-145416,omitempty"`
				Cve2026145417 *struct{} `json:"CVE-2026-145417,omitempty"`
				Cve2026145419 *struct{} `json:"CVE-2026-145419,omitempty"`
				Cve2026145420 *struct{} `json:"CVE-2026-145420,omitempty"`
				Cve2026145421 *struct{} `json:"CVE-2026-145421,omitempty"`
				Cve2026145424 *struct{} `json:"CVE-2026-145424,omitempty"`
				Cve2026145426 *struct{} `json:"CVE-2026-145426,omitempty"`
				Cve2026145427 *struct{} `json:"CVE-2026-145427,omitempty"`
				Cve2026145430 *struct{} `json:"CVE-2026-145430,omitempty"`
				Cve2026145436 *struct{} `json:"CVE-2026-145436,omitempty"`
				Cve2026145439 *struct{} `json:"CVE-2026-145439,omitempty"`
				Cve2026145441 *struct{} `json:"CVE-2026-145441,omitempty"`
				Cve2026145442 *struct{} `json:"CVE-2026-145442,omitempty"`
				Cve202643761  *struct{} `json:"CVE-2026-43761,omitempty"`
				Cve202664706  *struct{} `json:"CVE-2026-64706,omitempty"`
				Cve202665386  *struct{} `json:"CVE-2026-65386,omitempty"`
				Cve202665387  *struct{} `json:"CVE-2026-65387,omitempty"`
				Cve202665394  *struct{} `json:"CVE-2026-65394,omitempty"`
				Cve202665400  *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2026-65400,omitempty"`
				Cve202684557 *struct{} `json:"CVE-2026-84557,omitempty"`
				Cve202684608 *struct{} `json:"CVE-2026-84608,omitempty"`
				Cve202686869 *struct{} `json:"CVE-2026-86869,omitempty"`
				Cve202686982 *struct{} `json:"CVE-2026-86982,omitempty"`
			} `json:"CVEs"`
			DaysSincePreviousRelease int       `json:"DaysSincePreviousRelease"`
			DeviceScope              string    `json:"DeviceScope"`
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
			Builds    []struct {
				Build            string   `json:"Build"`
				SupportedDevices []string `json:"SupportedDevices"`
			} `json:"Builds,omitempty"`
			CvEs struct {
				Cve20141745  *struct{} `json:"CVE-2014-1745,omitempty"`
				Cve20161246  *struct{} `json:"CVE-2016-1246,omitempty"`
				Cve201825032 *struct{} `json:"CVE-2018-25032,omitempty"`
				Cve20195598  *struct{} `json:"CVE-2019-5598,omitempty"`
				Cve202019185 *struct{} `json:"CVE-2020-19185,omitempty"`
				Cve202019186 *struct{} `json:"CVE-2020-19186,omitempty"`
				Cve202019187 *struct{} `json:"CVE-2020-19187,omitempty"`
				Cve202019188 *struct{} `json:"CVE-2020-19188,omitempty"`
				Cve202019189 *struct{} `json:"CVE-2020-19189,omitempty"`
				Cve202019190 *struct{} `json:"CVE-2020-19190,omitempty"`
				Cve20209846  *struct{} `json:"CVE-2020-9846,omitempty"`
				Cve202122945 *struct{} `json:"CVE-2021-22945,omitempty"`
				Cve202122946 *struct{} `json:"CVE-2021-22946,omitempty"`
				Cve202122947 *struct{} `json:"CVE-2021-22947,omitempty"`
				Cve202128544 *struct{} `json:"CVE-2021-28544,omitempty"`
				Cve202130767 *struct{} `json:"CVE-2021-30767,omitempty"`
				Cve202130808 *struct{} `json:"CVE-2021-30808,omitempty"`
				Cve202130809 *struct{} `json:"CVE-2021-30809,omitempty"`
				Cve202130813 *struct{} `json:"CVE-2021-30813,omitempty"`
				Cve202130814 *struct{} `json:"CVE-2021-30814,omitempty"`
				Cve202130818 *struct{} `json:"CVE-2021-30818,omitempty"`
				Cve202130821 *struct{} `json:"CVE-2021-30821,omitempty"`
				Cve202130823 *struct{} `json:"CVE-2021-30823,omitempty"`
				Cve202130824 *struct{} `json:"CVE-2021-30824,omitempty"`
				Cve202130831 *struct{} `json:"CVE-2021-30831,omitempty"`
				Cve202130833 *struct{} `json:"CVE-2021-30833,omitempty"`
				Cve202130836 *struct{} `json:"CVE-2021-30836,omitempty"`
				Cve202130840 *struct{} `json:"CVE-2021-30840,omitempty"`
				Cve202130846 *struct{} `json:"CVE-2021-30846,omitempty"`
				Cve202130848 *struct{} `json:"CVE-2021-30848,omitempty"`
				Cve202130849 *struct{} `json:"CVE-2021-30849,omitempty"`
				Cve202130851 *struct{} `json:"CVE-2021-30851,omitempty"`
				Cve202130852 *struct{} `json:"CVE-2021-30852,omitempty"`
				Cve202130861 *struct{} `json:"CVE-2021-30861,omitempty"`
				Cve202130864 *struct{} `json:"CVE-2021-30864,omitempty"`
				Cve202130866 *struct{} `json:"CVE-2021-30866,omitempty"`
				Cve202130867 *struct{} `json:"CVE-2021-30867,omitempty"`
				Cve202130868 *struct{} `json:"CVE-2021-30868,omitempty"`
				Cve202130873 *struct{} `json:"CVE-2021-30873,omitempty"`
				Cve202130874 *struct{} `json:"CVE-2021-30874,omitempty"`
				Cve202130876 *struct{} `json:"CVE-2021-30876,omitempty"`
				Cve202130877 *struct{} `json:"CVE-2021-30877,omitempty"`
				Cve202130879 *struct{} `json:"CVE-2021-30879,omitempty"`
				Cve202130880 *struct{} `json:"CVE-2021-30880,omitempty"`
				Cve202130881 *struct{} `json:"CVE-2021-30881,omitempty"`
				Cve202130883 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2021-30883,omitempty"`
				Cve202130884 *struct{} `json:"CVE-2021-30884,omitempty"`
				Cve202130886 *struct{} `json:"CVE-2021-30886,omitempty"`
				Cve202130887 *struct{} `json:"CVE-2021-30887,omitempty"`
				Cve202130888 *struct{} `json:"CVE-2021-30888,omitempty"`
				Cve202130889 *struct{} `json:"CVE-2021-30889,omitempty"`
				Cve202130890 *struct{} `json:"CVE-2021-30890,omitempty"`
				Cve202130892 *struct{} `json:"CVE-2021-30892,omitempty"`
				Cve202130895 *struct{} `json:"CVE-2021-30895,omitempty"`
				Cve202130896 *struct{} `json:"CVE-2021-30896,omitempty"`
				Cve202130897 *struct{} `json:"CVE-2021-30897,omitempty"`
				Cve202130899 *struct{} `json:"CVE-2021-30899,omitempty"`
				Cve202130901 *struct{} `json:"CVE-2021-30901,omitempty"`
				Cve202130903 *struct{} `json:"CVE-2021-30903,omitempty"`
				Cve202130904 *struct{} `json:"CVE-2021-30904,omitempty"`
				Cve202130905 *struct{} `json:"CVE-2021-30905,omitempty"`
				Cve202130906 *struct{} `json:"CVE-2021-30906,omitempty"`
				Cve202130907 *struct{} `json:"CVE-2021-30907,omitempty"`
				Cve202130908 *struct{} `json:"CVE-2021-30908,omitempty"`
				Cve202130909 *struct{} `json:"CVE-2021-30909,omitempty"`
				Cve202130910 *struct{} `json:"CVE-2021-30910,omitempty"`
				Cve202130911 *struct{} `json:"CVE-2021-30911,omitempty"`
				Cve202130912 *struct{} `json:"CVE-2021-30912,omitempty"`
				Cve202130913 *struct{} `json:"CVE-2021-30913,omitempty"`
				Cve202130915 *struct{} `json:"CVE-2021-30915,omitempty"`
				Cve202130916 *struct{} `json:"CVE-2021-30916,omitempty"`
				Cve202130917 *struct{} `json:"CVE-2021-30917,omitempty"`
				Cve202130918 *struct{} `json:"CVE-2021-30918,omitempty"`
				Cve202130919 *struct{} `json:"CVE-2021-30919,omitempty"`
				Cve202130920 *struct{} `json:"CVE-2021-30920,omitempty"`
				Cve202130922 *struct{} `json:"CVE-2021-30922,omitempty"`
				Cve202130923 *struct{} `json:"CVE-2021-30923,omitempty"`
				Cve202130924 *struct{} `json:"CVE-2021-30924,omitempty"`
				Cve202130926 *struct{} `json:"CVE-2021-30926,omitempty"`
				Cve202130927 *struct{} `json:"CVE-2021-30927,omitempty"`
				Cve202130929 *struct{} `json:"CVE-2021-30929,omitempty"`
				Cve202130930 *struct{} `json:"CVE-2021-30930,omitempty"`
				Cve202130931 *struct{} `json:"CVE-2021-30931,omitempty"`
				Cve202130933 *struct{} `json:"CVE-2021-30933,omitempty"`
				Cve202130934 *struct{} `json:"CVE-2021-30934,omitempty"`
				Cve202130935 *struct{} `json:"CVE-2021-30935,omitempty"`
				Cve202130936 *struct{} `json:"CVE-2021-30936,omitempty"`
				Cve202130937 *struct{} `json:"CVE-2021-30937,omitempty"`
				Cve202130938 *struct{} `json:"CVE-2021-30938,omitempty"`
				Cve202130939 *struct{} `json:"CVE-2021-30939,omitempty"`
				Cve202130940 *struct{} `json:"CVE-2021-30940,omitempty"`
				Cve202130941 *struct{} `json:"CVE-2021-30941,omitempty"`
				Cve202130942 *struct{} `json:"CVE-2021-30942,omitempty"`
				Cve202130943 *struct{} `json:"CVE-2021-30943,omitempty"`
				Cve202130944 *struct{} `json:"CVE-2021-30944,omitempty"`
				Cve202130945 *struct{} `json:"CVE-2021-30945,omitempty"`
				Cve202130946 *struct{} `json:"CVE-2021-30946,omitempty"`
				Cve202130947 *struct{} `json:"CVE-2021-30947,omitempty"`
				Cve202130949 *struct{} `json:"CVE-2021-30949,omitempty"`
				Cve202130950 *struct{} `json:"CVE-2021-30950,omitempty"`
				Cve202130951 *struct{} `json:"CVE-2021-30951,omitempty"`
				Cve202130952 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2021-30952,omitempty"`
				Cve202130953 *struct{} `json:"CVE-2021-30953,omitempty"`
				Cve202130954 *struct{} `json:"CVE-2021-30954,omitempty"`
				Cve202130955 *struct{} `json:"CVE-2021-30955,omitempty"`
				Cve202130957 *struct{} `json:"CVE-2021-30957,omitempty"`
				Cve202130958 *struct{} `json:"CVE-2021-30958,omitempty"`
				Cve202130960 *struct{} `json:"CVE-2021-30960,omitempty"`
				Cve202130964 *struct{} `json:"CVE-2021-30964,omitempty"`
				Cve202130965 *struct{} `json:"CVE-2021-30965,omitempty"`
				Cve202130966 *struct{} `json:"CVE-2021-30966,omitempty"`
				Cve202130968 *struct{} `json:"CVE-2021-30968,omitempty"`
				Cve202130970 *struct{} `json:"CVE-2021-30970,omitempty"`
				Cve202130971 *struct{} `json:"CVE-2021-30971,omitempty"`
				Cve202130972 *struct{} `json:"CVE-2021-30972,omitempty"`
				Cve202130973 *struct{} `json:"CVE-2021-30973,omitempty"`
				Cve202130975 *struct{} `json:"CVE-2021-30975,omitempty"`
				Cve202130976 *struct{} `json:"CVE-2021-30976,omitempty"`
				Cve202130977 *struct{} `json:"CVE-2021-30977,omitempty"`
				Cve202130979 *struct{} `json:"CVE-2021-30979,omitempty"`
				Cve202130980 *struct{} `json:"CVE-2021-30980,omitempty"`
				Cve202130981 *struct{} `json:"CVE-2021-30981,omitempty"`
				Cve202130982 *struct{} `json:"CVE-2021-30982,omitempty"`
				Cve202130984 *struct{} `json:"CVE-2021-30984,omitempty"`
				Cve202130986 *struct{} `json:"CVE-2021-30986,omitempty"`
				Cve202130987 *struct{} `json:"CVE-2021-30987,omitempty"`
				Cve202130990 *struct{} `json:"CVE-2021-30990,omitempty"`
				Cve202130993 *struct{} `json:"CVE-2021-30993,omitempty"`
				Cve202130994 *struct{} `json:"CVE-2021-30994,omitempty"`
				Cve202130995 *struct{} `json:"CVE-2021-30995,omitempty"`
				Cve202130996 *struct{} `json:"CVE-2021-30996,omitempty"`
				Cve202131000 *struct{} `json:"CVE-2021-31000,omitempty"`
				Cve202131002 *struct{} `json:"CVE-2021-31002,omitempty"`
				Cve202131004 *struct{} `json:"CVE-2021-31004,omitempty"`
				Cve202131005 *struct{} `json:"CVE-2021-31005,omitempty"`
				Cve202131007 *struct{} `json:"CVE-2021-31007,omitempty"`
				Cve202131008 *struct{} `json:"CVE-2021-31008,omitempty"`
				Cve202131009 *struct{} `json:"CVE-2021-31009,omitempty"`
				Cve202131011 *struct{} `json:"CVE-2021-31011,omitempty"`
				Cve202131013 *struct{} `json:"CVE-2021-31013,omitempty"`
				Cve202136690 *struct{} `json:"CVE-2021-36690,omitempty"`
				Cve202136976 *struct{} `json:"CVE-2021-36976,omitempty"`
				Cve202139537 *struct{} `json:"CVE-2021-39537,omitempty"`
				Cve20214136  *struct{} `json:"CVE-2021-4136,omitempty"`
				Cve20214166  *struct{} `json:"CVE-2021-4166,omitempty"`
				Cve20214173  *struct{} `json:"CVE-2021-4173,omitempty"`
				Cve20214187  *struct{} `json:"CVE-2021-4187,omitempty"`
				Cve20214192  *struct{} `json:"CVE-2021-4192,omitempty"`
				Cve20214193  *struct{} `json:"CVE-2021-4193,omitempty"`
				Cve202144224 *struct{} `json:"CVE-2021-44224,omitempty"`
				Cve202144790 *struct{} `json:"CVE-2021-44790,omitempty"`
				Cve202145444 *struct{} `json:"CVE-2021-45444,omitempty"`
				Cve202146059 *struct{} `json:"CVE-2021-46059,omitempty"`
				Cve20220108  *struct{} `json:"CVE-2022-0108,omitempty"`
				Cve20220128  *struct{} `json:"CVE-2022-0128,omitempty"`
				Cve20220156  *struct{} `json:"CVE-2022-0156,omitempty"`
				Cve20220158  *struct{} `json:"CVE-2022-0158,omitempty"`
				Cve20220261  *struct{} `json:"CVE-2022-0261,omitempty"`
				Cve20220318  *struct{} `json:"CVE-2022-0318,omitempty"`
				Cve20220319  *struct{} `json:"CVE-2022-0319,omitempty"`
				Cve20220351  *struct{} `json:"CVE-2022-0351,omitempty"`
				Cve20220359  *struct{} `json:"CVE-2022-0359,omitempty"`
				Cve20220361  *struct{} `json:"CVE-2022-0361,omitempty"`
				Cve20220368  *struct{} `json:"CVE-2022-0368,omitempty"`
				Cve20220392  *struct{} `json:"CVE-2022-0392,omitempty"`
				Cve20220530  *struct{} `json:"CVE-2022-0530,omitempty"`
				Cve20220554  *struct{} `json:"CVE-2022-0554,omitempty"`
				Cve20220572  *struct{} `json:"CVE-2022-0572,omitempty"`
				Cve20220629  *struct{} `json:"CVE-2022-0629,omitempty"`
				Cve20220685  *struct{} `json:"CVE-2022-0685,omitempty"`
				Cve20220696  *struct{} `json:"CVE-2022-0696,omitempty"`
				Cve20220714  *struct{} `json:"CVE-2022-0714,omitempty"`
				Cve20220729  *struct{} `json:"CVE-2022-0729,omitempty"`
				Cve20220778  *struct{} `json:"CVE-2022-0778,omitempty"`
				Cve20220943  *struct{} `json:"CVE-2022-0943,omitempty"`
				Cve20221381  *struct{} `json:"CVE-2022-1381,omitempty"`
				Cve20221420  *struct{} `json:"CVE-2022-1420,omitempty"`
				Cve20221616  *struct{} `json:"CVE-2022-1616,omitempty"`
				Cve20221619  *struct{} `json:"CVE-2022-1619,omitempty"`
				Cve20221620  *struct{} `json:"CVE-2022-1620,omitempty"`
				Cve20221621  *struct{} `json:"CVE-2022-1621,omitempty"`
				Cve20221622  *struct{} `json:"CVE-2022-1622,omitempty"`
				Cve20221629  *struct{} `json:"CVE-2022-1629,omitempty"`
				Cve20221674  *struct{} `json:"CVE-2022-1674,omitempty"`
				Cve20221720  *struct{} `json:"CVE-2022-1720,omitempty"`
				Cve20221725  *struct{} `json:"CVE-2022-1725,omitempty"`
				Cve20221733  *struct{} `json:"CVE-2022-1733,omitempty"`
				Cve20221735  *struct{} `json:"CVE-2022-1735,omitempty"`
				Cve20221769  *struct{} `json:"CVE-2022-1769,omitempty"`
				Cve20221851  *struct{} `json:"CVE-2022-1851,omitempty"`
				Cve20221897  *struct{} `json:"CVE-2022-1897,omitempty"`
				Cve20221898  *struct{} `json:"CVE-2022-1898,omitempty"`
				Cve20221927  *struct{} `json:"CVE-2022-1927,omitempty"`
				Cve20221942  *struct{} `json:"CVE-2022-1942,omitempty"`
				Cve20221968  *struct{} `json:"CVE-2022-1968,omitempty"`
				Cve20222000  *struct{} `json:"CVE-2022-2000,omitempty"`
				Cve20222042  *struct{} `json:"CVE-2022-2042,omitempty"`
				Cve20222124  *struct{} `json:"CVE-2022-2124,omitempty"`
				Cve20222125  *struct{} `json:"CVE-2022-2125,omitempty"`
				Cve20222126  *struct{} `json:"CVE-2022-2126,omitempty"`
				Cve202221658 *struct{} `json:"CVE-2022-21658,omitempty"`
				Cve202222578 *struct{} `json:"CVE-2022-22578,omitempty"`
				Cve202222579 *struct{} `json:"CVE-2022-22579,omitempty"`
				Cve202222582 *struct{} `json:"CVE-2022-22582,omitempty"`
				Cve202222583 *struct{} `json:"CVE-2022-22583,omitempty"`
				Cve202222584 *struct{} `json:"CVE-2022-22584,omitempty"`
				Cve202222585 *struct{} `json:"CVE-2022-22585,omitempty"`
				Cve202222586 *struct{} `json:"CVE-2022-22586,omitempty"`
				Cve202222587 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2022-22587,omitempty"`
				Cve202222589 *struct{} `json:"CVE-2022-22589,omitempty"`
				Cve202222590 *struct{} `json:"CVE-2022-22590,omitempty"`
				Cve202222591 *struct{} `json:"CVE-2022-22591,omitempty"`
				Cve202222592 *struct{} `json:"CVE-2022-22592,omitempty"`
				Cve202222593 *struct{} `json:"CVE-2022-22593,omitempty"`
				Cve202222594 *struct{} `json:"CVE-2022-22594,omitempty"`
				Cve202222597 *struct{} `json:"CVE-2022-22597,omitempty"`
				Cve202222599 *struct{} `json:"CVE-2022-22599,omitempty"`
				Cve202222600 *struct{} `json:"CVE-2022-22600,omitempty"`
				Cve202222609 *struct{} `json:"CVE-2022-22609,omitempty"`
				Cve202222610 *struct{} `json:"CVE-2022-22610,omitempty"`
				Cve202222611 *struct{} `json:"CVE-2022-22611,omitempty"`
				Cve202222612 *struct{} `json:"CVE-2022-22612,omitempty"`
				Cve202222613 *struct{} `json:"CVE-2022-22613,omitempty"`
				Cve202222614 *struct{} `json:"CVE-2022-22614,omitempty"`
				Cve202222615 *struct{} `json:"CVE-2022-22615,omitempty"`
				Cve202222616 *struct{} `json:"CVE-2022-22616,omitempty"`
				Cve202222617 *struct{} `json:"CVE-2022-22617,omitempty"`
				Cve202222620 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2022-22620,omitempty"`
				Cve202222621 *struct{} `json:"CVE-2022-22621,omitempty"`
				Cve202222624 *struct{} `json:"CVE-2022-22624,omitempty"`
				Cve202222625 *struct{} `json:"CVE-2022-22625,omitempty"`
				Cve202222626 *struct{} `json:"CVE-2022-22626,omitempty"`
				Cve202222627 *struct{} `json:"CVE-2022-22627,omitempty"`
				Cve202222628 *struct{} `json:"CVE-2022-22628,omitempty"`
				Cve202222629 *struct{} `json:"CVE-2022-22629,omitempty"`
				Cve202222630 *struct{} `json:"CVE-2022-22630,omitempty"`
				Cve202222631 *struct{} `json:"CVE-2022-22631,omitempty"`
				Cve202222632 *struct{} `json:"CVE-2022-22632,omitempty"`
				Cve202222633 *struct{} `json:"CVE-2022-22633,omitempty"`
				Cve202222637 *struct{} `json:"CVE-2022-22637,omitempty"`
				Cve202222638 *struct{} `json:"CVE-2022-22638,omitempty"`
				Cve202222639 *struct{} `json:"CVE-2022-22639,omitempty"`
				Cve202222640 *struct{} `json:"CVE-2022-22640,omitempty"`
				Cve202222641 *struct{} `json:"CVE-2022-22641,omitempty"`
				Cve202222643 *struct{} `json:"CVE-2022-22643,omitempty"`
				Cve202222644 *struct{} `json:"CVE-2022-22644,omitempty"`
				Cve202222646 *struct{} `json:"CVE-2022-22646,omitempty"`
				Cve202222647 *struct{} `json:"CVE-2022-22647,omitempty"`
				Cve202222648 *struct{} `json:"CVE-2022-22648,omitempty"`
				Cve202222650 *struct{} `json:"CVE-2022-22650,omitempty"`
				Cve202222651 *struct{} `json:"CVE-2022-22651,omitempty"`
				Cve202222655 *struct{} `json:"CVE-2022-22655,omitempty"`
				Cve202222656 *struct{} `json:"CVE-2022-22656,omitempty"`
				Cve202222657 *struct{} `json:"CVE-2022-22657,omitempty"`
				Cve202222660 *struct{} `json:"CVE-2022-22660,omitempty"`
				Cve202222661 *struct{} `json:"CVE-2022-22661,omitempty"`
				Cve202222662 *struct{} `json:"CVE-2022-22662,omitempty"`
				Cve202222663 *struct{} `json:"CVE-2022-22663,omitempty"`
				Cve202222664 *struct{} `json:"CVE-2022-22664,omitempty"`
				Cve202222665 *struct{} `json:"CVE-2022-22665,omitempty"`
				Cve202222668 *struct{} `json:"CVE-2022-22668,omitempty"`
				Cve202222669 *struct{} `json:"CVE-2022-22669,omitempty"`
				Cve202222672 *struct{} `json:"CVE-2022-22672,omitempty"`
				Cve202222674 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2022-22674,omitempty"`
				Cve202222675 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2022-22675,omitempty"`
				Cve202222676 *struct{} `json:"CVE-2022-22676,omitempty"`
				Cve202222677 *struct{} `json:"CVE-2022-22677,omitempty"`
				Cve202222719 *struct{} `json:"CVE-2022-22719,omitempty"`
				Cve202222720 *struct{} `json:"CVE-2022-22720,omitempty"`
				Cve202222721 *struct{} `json:"CVE-2022-22721,omitempty"`
				Cve20222294  *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2022-2294,omitempty"`
				Cve202223308 *struct{} `json:"CVE-2022-23308,omitempty"`
				Cve202224070 *struct{} `json:"CVE-2022-24070,omitempty"`
				Cve202224836 *struct{} `json:"CVE-2022-24836,omitempty"`
				Cve202226688 *struct{} `json:"CVE-2022-26688,omitempty"`
				Cve202226690 *struct{} `json:"CVE-2022-26690,omitempty"`
				Cve202226691 *struct{} `json:"CVE-2022-26691,omitempty"`
				Cve202226693 *struct{} `json:"CVE-2022-26693,omitempty"`
				Cve202226694 *struct{} `json:"CVE-2022-26694,omitempty"`
				Cve202226696 *struct{} `json:"CVE-2022-26696,omitempty"`
				Cve202226697 *struct{} `json:"CVE-2022-26697,omitempty"`
				Cve202226698 *struct{} `json:"CVE-2022-26698,omitempty"`
				Cve202226699 *struct{} `json:"CVE-2022-26699,omitempty"`
				Cve202226700 *struct{} `json:"CVE-2022-26700,omitempty"`
				Cve202226701 *struct{} `json:"CVE-2022-26701,omitempty"`
				Cve202226704 *struct{} `json:"CVE-2022-26704,omitempty"`
				Cve202226706 *struct{} `json:"CVE-2022-26706,omitempty"`
				Cve202226707 *struct{} `json:"CVE-2022-26707,omitempty"`
				Cve202226708 *struct{} `json:"CVE-2022-26708,omitempty"`
				Cve202226709 *struct{} `json:"CVE-2022-26709,omitempty"`
				Cve202226710 *struct{} `json:"CVE-2022-26710,omitempty"`
				Cve202226711 *struct{} `json:"CVE-2022-26711,omitempty"`
				Cve202226712 *struct{} `json:"CVE-2022-26712,omitempty"`
				Cve202226714 *struct{} `json:"CVE-2022-26714,omitempty"`
				Cve202226715 *struct{} `json:"CVE-2022-26715,omitempty"`
				Cve202226716 *struct{} `json:"CVE-2022-26716,omitempty"`
				Cve202226717 *struct{} `json:"CVE-2022-26717,omitempty"`
				Cve202226718 *struct{} `json:"CVE-2022-26718,omitempty"`
				Cve202226719 *struct{} `json:"CVE-2022-26719,omitempty"`
				Cve202226720 *struct{} `json:"CVE-2022-26720,omitempty"`
				Cve202226721 *struct{} `json:"CVE-2022-26721,omitempty"`
				Cve202226722 *struct{} `json:"CVE-2022-26722,omitempty"`
				Cve202226723 *struct{} `json:"CVE-2022-26723,omitempty"`
				Cve202226725 *struct{} `json:"CVE-2022-26725,omitempty"`
				Cve202226726 *struct{} `json:"CVE-2022-26726,omitempty"`
				Cve202226727 *struct{} `json:"CVE-2022-26727,omitempty"`
				Cve202226728 *struct{} `json:"CVE-2022-26728,omitempty"`
				Cve202226730 *struct{} `json:"CVE-2022-26730,omitempty"`
				Cve202226731 *struct{} `json:"CVE-2022-26731,omitempty"`
				Cve202226736 *struct{} `json:"CVE-2022-26736,omitempty"`
				Cve202226737 *struct{} `json:"CVE-2022-26737,omitempty"`
				Cve202226738 *struct{} `json:"CVE-2022-26738,omitempty"`
				Cve202226739 *struct{} `json:"CVE-2022-26739,omitempty"`
				Cve202226740 *struct{} `json:"CVE-2022-26740,omitempty"`
				Cve202226741 *struct{} `json:"CVE-2022-26741,omitempty"`
				Cve202226742 *struct{} `json:"CVE-2022-26742,omitempty"`
				Cve202226743 *struct{} `json:"CVE-2022-26743,omitempty"`
				Cve202226745 *struct{} `json:"CVE-2022-26745,omitempty"`
				Cve202226746 *struct{} `json:"CVE-2022-26746,omitempty"`
				Cve202226748 *struct{} `json:"CVE-2022-26748,omitempty"`
				Cve202226749 *struct{} `json:"CVE-2022-26749,omitempty"`
				Cve202226750 *struct{} `json:"CVE-2022-26750,omitempty"`
				Cve202226751 *struct{} `json:"CVE-2022-26751,omitempty"`
				Cve202226752 *struct{} `json:"CVE-2022-26752,omitempty"`
				Cve202226753 *struct{} `json:"CVE-2022-26753,omitempty"`
				Cve202226754 *struct{} `json:"CVE-2022-26754,omitempty"`
				Cve202226755 *struct{} `json:"CVE-2022-26755,omitempty"`
				Cve202226756 *struct{} `json:"CVE-2022-26756,omitempty"`
				Cve202226757 *struct{} `json:"CVE-2022-26757,omitempty"`
				Cve202226758 *struct{} `json:"CVE-2022-26758,omitempty"`
				Cve202226761 *struct{} `json:"CVE-2022-26761,omitempty"`
				Cve202226762 *struct{} `json:"CVE-2022-26762,omitempty"`
				Cve202226763 *struct{} `json:"CVE-2022-26763,omitempty"`
				Cve202226764 *struct{} `json:"CVE-2022-26764,omitempty"`
				Cve202226765 *struct{} `json:"CVE-2022-26765,omitempty"`
				Cve202226766 *struct{} `json:"CVE-2022-26766,omitempty"`
				Cve202226767 *struct{} `json:"CVE-2022-26767,omitempty"`
				Cve202226768 *struct{} `json:"CVE-2022-26768,omitempty"`
				Cve202226769 *struct{} `json:"CVE-2022-26769,omitempty"`
				Cve202226770 *struct{} `json:"CVE-2022-26770,omitempty"`
				Cve202226772 *struct{} `json:"CVE-2022-26772,omitempty"`
				Cve202226775 *struct{} `json:"CVE-2022-26775,omitempty"`
				Cve202226776 *struct{} `json:"CVE-2022-26776,omitempty"`
				Cve202226981 *struct{} `json:"CVE-2022-26981,omitempty"`
				Cve202228739 *struct{} `json:"CVE-2022-28739,omitempty"`
				Cve202229046 *struct{} `json:"CVE-2022-29046,omitempty"`
				Cve202229048 *struct{} `json:"CVE-2022-29048,omitempty"`
				Cve202229181 *struct{} `json:"CVE-2022-29181,omitempty"`
				Cve202229458 *struct{} `json:"CVE-2022-29458,omitempty"`
				Cve202232205 *struct{} `json:"CVE-2022-32205,omitempty"`
				Cve202232206 *struct{} `json:"CVE-2022-32206,omitempty"`
				Cve202232207 *struct{} `json:"CVE-2022-32207,omitempty"`
				Cve202232208 *struct{} `json:"CVE-2022-32208,omitempty"`
				Cve202232221 *struct{} `json:"CVE-2022-32221,omitempty"`
				Cve202232781 *struct{} `json:"CVE-2022-32781,omitempty"`
				Cve202232782 *struct{} `json:"CVE-2022-32782,omitempty"`
				Cve202232783 *struct{} `json:"CVE-2022-32783,omitempty"`
				Cve202232785 *struct{} `json:"CVE-2022-32785,omitempty"`
				Cve202232786 *struct{} `json:"CVE-2022-32786,omitempty"`
				Cve202232787 *struct{} `json:"CVE-2022-32787,omitempty"`
				Cve202232788 *struct{} `json:"CVE-2022-32788,omitempty"`
				Cve202232789 *struct{} `json:"CVE-2022-32789,omitempty"`
				Cve202232790 *struct{} `json:"CVE-2022-32790,omitempty"`
				Cve202232792 *struct{} `json:"CVE-2022-32792,omitempty"`
				Cve202232793 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2022-32793,omitempty"`
				Cve202232794 *struct{} `json:"CVE-2022-32794,omitempty"`
				Cve202232796 *struct{} `json:"CVE-2022-32796,omitempty"`
				Cve202232797 *struct{} `json:"CVE-2022-32797,omitempty"`
				Cve202232798 *struct{} `json:"CVE-2022-32798,omitempty"`
				Cve202232799 *struct{} `json:"CVE-2022-32799,omitempty"`
				Cve202232800 *struct{} `json:"CVE-2022-32800,omitempty"`
				Cve202232801 *struct{} `json:"CVE-2022-32801,omitempty"`
				Cve202232802 *struct{} `json:"CVE-2022-32802,omitempty"`
				Cve202232805 *struct{} `json:"CVE-2022-32805,omitempty"`
				Cve202232807 *struct{} `json:"CVE-2022-32807,omitempty"`
				Cve202232809 *struct{} `json:"CVE-2022-32809,omitempty"`
				Cve202232810 *struct{} `json:"CVE-2022-32810,omitempty"`
				Cve202232811 *struct{} `json:"CVE-2022-32811,omitempty"`
				Cve202232812 *struct{} `json:"CVE-2022-32812,omitempty"`
				Cve202232813 *struct{} `json:"CVE-2022-32813,omitempty"`
				Cve202232814 *struct{} `json:"CVE-2022-32814,omitempty"`
				Cve202232815 *struct{} `json:"CVE-2022-32815,omitempty"`
				Cve202232816 *struct{} `json:"CVE-2022-32816,omitempty"`
				Cve202232817 *struct{} `json:"CVE-2022-32817,omitempty"`
				Cve202232818 *struct{} `json:"CVE-2022-32818,omitempty"`
				Cve202232819 *struct{} `json:"CVE-2022-32819,omitempty"`
				Cve202232820 *struct{} `json:"CVE-2022-32820,omitempty"`
				Cve202232821 *struct{} `json:"CVE-2022-32821,omitempty"`
				Cve202232823 *struct{} `json:"CVE-2022-32823,omitempty"`
				Cve202232825 *struct{} `json:"CVE-2022-32825,omitempty"`
				Cve202232826 *struct{} `json:"CVE-2022-32826,omitempty"`
				Cve202232827 *struct{} `json:"CVE-2022-32827,omitempty"`
				Cve202232828 *struct{} `json:"CVE-2022-32828,omitempty"`
				Cve202232829 *struct{} `json:"CVE-2022-32829,omitempty"`
				Cve202232831 *struct{} `json:"CVE-2022-32831,omitempty"`
				Cve202232832 *struct{} `json:"CVE-2022-32832,omitempty"`
				Cve202232833 *struct{} `json:"CVE-2022-32833,omitempty"`
				Cve202232834 *struct{} `json:"CVE-2022-32834,omitempty"`
				Cve202232837 *struct{} `json:"CVE-2022-32837,omitempty"`
				Cve202232838 *struct{} `json:"CVE-2022-32838,omitempty"`
				Cve202232839 *struct{} `json:"CVE-2022-32839,omitempty"`
				Cve202232840 *struct{} `json:"CVE-2022-32840,omitempty"`
				Cve202232841 *struct{} `json:"CVE-2022-32841,omitempty"`
				Cve202232842 *struct{} `json:"CVE-2022-32842,omitempty"`
				Cve202232843 *struct{} `json:"CVE-2022-32843,omitempty"`
				Cve202232845 *struct{} `json:"CVE-2022-32845,omitempty"`
				Cve202232847 *struct{} `json:"CVE-2022-32847,omitempty"`
				Cve202232848 *struct{} `json:"CVE-2022-32848,omitempty"`
				Cve202232849 *struct{} `json:"CVE-2022-32849,omitempty"`
				Cve202232851 *struct{} `json:"CVE-2022-32851,omitempty"`
				Cve202232852 *struct{} `json:"CVE-2022-32852,omitempty"`
				Cve202232853 *struct{} `json:"CVE-2022-32853,omitempty"`
				Cve202232857 *struct{} `json:"CVE-2022-32857,omitempty"`
				Cve202232858 *struct{} `json:"CVE-2022-32858,omitempty"`
				Cve202232860 *struct{} `json:"CVE-2022-32860,omitempty"`
				Cve202232861 *struct{} `json:"CVE-2022-32861,omitempty"`
				Cve202232862 *struct{} `json:"CVE-2022-32862,omitempty"`
				Cve202232863 *struct{} `json:"CVE-2022-32863,omitempty"`
				Cve202232864 *struct{} `json:"CVE-2022-32864,omitempty"`
				Cve202232865 *struct{} `json:"CVE-2022-32865,omitempty"`
				Cve202232866 *struct{} `json:"CVE-2022-32866,omitempty"`
				Cve202232867 *struct{} `json:"CVE-2022-32867,omitempty"`
				Cve202232870 *struct{} `json:"CVE-2022-32870,omitempty"`
				Cve202232875 *struct{} `json:"CVE-2022-32875,omitempty"`
				Cve202232876 *struct{} `json:"CVE-2022-32876,omitempty"`
				Cve202232877 *struct{} `json:"CVE-2022-32877,omitempty"`
				Cve202232879 *struct{} `json:"CVE-2022-32879,omitempty"`
				Cve202232880 *struct{} `json:"CVE-2022-32880,omitempty"`
				Cve202232881 *struct{} `json:"CVE-2022-32881,omitempty"`
				Cve202232882 *struct{} `json:"CVE-2022-32882,omitempty"`
				Cve202232883 *struct{} `json:"CVE-2022-32883,omitempty"`
				Cve202232885 *struct{} `json:"CVE-2022-32885,omitempty"`
				Cve202232886 *struct{} `json:"CVE-2022-32886,omitempty"`
				Cve202232888 *struct{} `json:"CVE-2022-32888,omitempty"`
				Cve202232889 *struct{} `json:"CVE-2022-32889,omitempty"`
				Cve202232890 *struct{} `json:"CVE-2022-32890,omitempty"`
				Cve202232892 *struct{} `json:"CVE-2022-32892,omitempty"`
				Cve202232893 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2022-32893,omitempty"`
				Cve202232894 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2022-32894,omitempty"`
				Cve202232895 *struct{} `json:"CVE-2022-32895,omitempty"`
				Cve202232896 *struct{} `json:"CVE-2022-32896,omitempty"`
				Cve202232897 *struct{} `json:"CVE-2022-32897,omitempty"`
				Cve202232898 *struct{} `json:"CVE-2022-32898,omitempty"`
				Cve202232899 *struct{} `json:"CVE-2022-32899,omitempty"`
				Cve202232900 *struct{} `json:"CVE-2022-32900,omitempty"`
				Cve202232902 *struct{} `json:"CVE-2022-32902,omitempty"`
				Cve202232904 *struct{} `json:"CVE-2022-32904,omitempty"`
				Cve202232905 *struct{} `json:"CVE-2022-32905,omitempty"`
				Cve202232907 *struct{} `json:"CVE-2022-32907,omitempty"`
				Cve202232908 *struct{} `json:"CVE-2022-32908,omitempty"`
				Cve202232910 *struct{} `json:"CVE-2022-32910,omitempty"`
				Cve202232911 *struct{} `json:"CVE-2022-32911,omitempty"`
				Cve202232912 *struct{} `json:"CVE-2022-32912,omitempty"`
				Cve202232913 *struct{} `json:"CVE-2022-32913,omitempty"`
				Cve202232914 *struct{} `json:"CVE-2022-32914,omitempty"`
				Cve202232915 *struct{} `json:"CVE-2022-32915,omitempty"`
				Cve202232917 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2022-32917,omitempty"`
				Cve202232918 *struct{} `json:"CVE-2022-32918,omitempty"`
				Cve202232919 *struct{} `json:"CVE-2022-32919,omitempty"`
				Cve202232922 *struct{} `json:"CVE-2022-32922,omitempty"`
				Cve202232923 *struct{} `json:"CVE-2022-32923,omitempty"`
				Cve202232924 *struct{} `json:"CVE-2022-32924,omitempty"`
				Cve202232926 *struct{} `json:"CVE-2022-32926,omitempty"`
				Cve202232928 *struct{} `json:"CVE-2022-32928,omitempty"`
				Cve202232931 *struct{} `json:"CVE-2022-32931,omitempty"`
				Cve202232933 *struct{} `json:"CVE-2022-32933,omitempty"`
				Cve202232934 *struct{} `json:"CVE-2022-32934,omitempty"`
				Cve202232935 *struct{} `json:"CVE-2022-32935,omitempty"`
				Cve202232936 *struct{} `json:"CVE-2022-32936,omitempty"`
				Cve202232938 *struct{} `json:"CVE-2022-32938,omitempty"`
				Cve202232940 *struct{} `json:"CVE-2022-32940,omitempty"`
				Cve202232941 *struct{} `json:"CVE-2022-32941,omitempty"`
				Cve202232942 *struct{} `json:"CVE-2022-32942,omitempty"`
				Cve202232943 *struct{} `json:"CVE-2022-32943,omitempty"`
				Cve202232944 *struct{} `json:"CVE-2022-32944,omitempty"`
				Cve202232945 *struct{} `json:"CVE-2022-32945,omitempty"`
				Cve202232947 *struct{} `json:"CVE-2022-32947,omitempty"`
				Cve202232948 *struct{} `json:"CVE-2022-32948,omitempty"`
				Cve20223437  *struct{} `json:"CVE-2022-3437,omitempty"`
				Cve202235252 *struct{} `json:"CVE-2022-35252,omitempty"`
				Cve202235260 *struct{} `json:"CVE-2022-35260,omitempty"`
				Cve20223705  *struct{} `json:"CVE-2022-3705,omitempty"`
				Cve202237434 *struct{} `json:"CVE-2022-37434,omitempty"`
				Cve20223970  *struct{} `json:"CVE-2022-3970,omitempty"`
				Cve202240303 *struct{} `json:"CVE-2022-40303,omitempty"`
				Cve202240304 *struct{} `json:"CVE-2022-40304,omitempty"`
				Cve202242788 *struct{} `json:"CVE-2022-42788,omitempty"`
				Cve202242789 *struct{} `json:"CVE-2022-42789,omitempty"`
				Cve202242790 *struct{} `json:"CVE-2022-42790,omitempty"`
				Cve202242791 *struct{} `json:"CVE-2022-42791,omitempty"`
				Cve202242793 *struct{} `json:"CVE-2022-42793,omitempty"`
				Cve202242795 *struct{} `json:"CVE-2022-42795,omitempty"`
				Cve202242796 *struct{} `json:"CVE-2022-42796,omitempty"`
				Cve202242798 *struct{} `json:"CVE-2022-42798,omitempty"`
				Cve202242799 *struct{} `json:"CVE-2022-42799,omitempty"`
				Cve202242800 *struct{} `json:"CVE-2022-42800,omitempty"`
				Cve202242801 *struct{} `json:"CVE-2022-42801,omitempty"`
				Cve202242803 *struct{} `json:"CVE-2022-42803,omitempty"`
				Cve202242805 *struct{} `json:"CVE-2022-42805,omitempty"`
				Cve202242806 *struct{} `json:"CVE-2022-42806,omitempty"`
				Cve202242807 *struct{} `json:"CVE-2022-42807,omitempty"`
				Cve202242808 *struct{} `json:"CVE-2022-42808,omitempty"`
				Cve202242809 *struct{} `json:"CVE-2022-42809,omitempty"`
				Cve202242810 *struct{} `json:"CVE-2022-42810,omitempty"`
				Cve202242811 *struct{} `json:"CVE-2022-42811,omitempty"`
				Cve202242813 *struct{} `json:"CVE-2022-42813,omitempty"`
				Cve202242814 *struct{} `json:"CVE-2022-42814,omitempty"`
				Cve202242815 *struct{} `json:"CVE-2022-42815,omitempty"`
				Cve202242816 *struct{} `json:"CVE-2022-42816,omitempty"`
				Cve202242818 *struct{} `json:"CVE-2022-42818,omitempty"`
				Cve202242819 *struct{} `json:"CVE-2022-42819,omitempty"`
				Cve202242820 *struct{} `json:"CVE-2022-42820,omitempty"`
				Cve202242821 *struct{} `json:"CVE-2022-42821,omitempty"`
				Cve202242823 *struct{} `json:"CVE-2022-42823,omitempty"`
				Cve202242824 *struct{} `json:"CVE-2022-42824,omitempty"`
				Cve202242825 *struct{} `json:"CVE-2022-42825,omitempty"`
				Cve202242826 *struct{} `json:"CVE-2022-42826,omitempty"`
				Cve202242828 *struct{} `json:"CVE-2022-42828,omitempty"`
				Cve202242829 *struct{} `json:"CVE-2022-42829,omitempty"`
				Cve202242830 *struct{} `json:"CVE-2022-42830,omitempty"`
				Cve202242831 *struct{} `json:"CVE-2022-42831,omitempty"`
				Cve202242832 *struct{} `json:"CVE-2022-42832,omitempty"`
				Cve202242833 *struct{} `json:"CVE-2022-42833,omitempty"`
				Cve202242834 *struct{} `json:"CVE-2022-42834,omitempty"`
				Cve202242837 *struct{} `json:"CVE-2022-42837,omitempty"`
				Cve202242838 *struct{} `json:"CVE-2022-42838,omitempty"`
				Cve202242839 *struct{} `json:"CVE-2022-42839,omitempty"`
				Cve202242840 *struct{} `json:"CVE-2022-42840,omitempty"`
				Cve202242841 *struct{} `json:"CVE-2022-42841,omitempty"`
				Cve202242842 *struct{} `json:"CVE-2022-42842,omitempty"`
				Cve202242843 *struct{} `json:"CVE-2022-42843,omitempty"`
				Cve202242845 *struct{} `json:"CVE-2022-42845,omitempty"`
				Cve202242847 *struct{} `json:"CVE-2022-42847,omitempty"`
				Cve202242852 *struct{} `json:"CVE-2022-42852,omitempty"`
				Cve202242853 *struct{} `json:"CVE-2022-42853,omitempty"`
				Cve202242854 *struct{} `json:"CVE-2022-42854,omitempty"`
				Cve202242855 *struct{} `json:"CVE-2022-42855,omitempty"`
				Cve202242856 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2022-42856,omitempty"`
				Cve202242857 *struct{} `json:"CVE-2022-42857,omitempty"`
				Cve202242858 *struct{} `json:"CVE-2022-42858,omitempty"`
				Cve202242859 *struct{} `json:"CVE-2022-42859,omitempty"`
				Cve202242860 *struct{} `json:"CVE-2022-42860,omitempty"`
				Cve202242861 *struct{} `json:"CVE-2022-42861,omitempty"`
				Cve202242862 *struct{} `json:"CVE-2022-42862,omitempty"`
				Cve202242863 *struct{} `json:"CVE-2022-42863,omitempty"`
				Cve202242864 *struct{} `json:"CVE-2022-42864,omitempty"`
				Cve202242865 *struct{} `json:"CVE-2022-42865,omitempty"`
				Cve202242866 *struct{} `json:"CVE-2022-42866,omitempty"`
				Cve202242867 *struct{} `json:"CVE-2022-42867,omitempty"`
				Cve202242915 *struct{} `json:"CVE-2022-42915,omitempty"`
				Cve202242916 *struct{} `json:"CVE-2022-42916,omitempty"`
				Cve202243454 *struct{} `json:"CVE-2022-43454,omitempty"`
				Cve202243551 *struct{} `json:"CVE-2022-43551,omitempty"`
				Cve202243552 *struct{} `json:"CVE-2022-43552,omitempty"`
				Cve202246689 *struct{} `json:"CVE-2022-46689,omitempty"`
				Cve202246690 *struct{} `json:"CVE-2022-46690,omitempty"`
				Cve202246691 *struct{} `json:"CVE-2022-46691,omitempty"`
				Cve202246692 *struct{} `json:"CVE-2022-46692,omitempty"`
				Cve202246693 *struct{} `json:"CVE-2022-46693,omitempty"`
				Cve202246695 *struct{} `json:"CVE-2022-46695,omitempty"`
				Cve202246696 *struct{} `json:"CVE-2022-46696,omitempty"`
				Cve202246697 *struct{} `json:"CVE-2022-46697,omitempty"`
				Cve202246698 *struct{} `json:"CVE-2022-46698,omitempty"`
				Cve202246699 *struct{} `json:"CVE-2022-46699,omitempty"`
				Cve202246700 *struct{} `json:"CVE-2022-46700,omitempty"`
				Cve202246701 *struct{} `json:"CVE-2022-46701,omitempty"`
				Cve202246703 *struct{} `json:"CVE-2022-46703,omitempty"`
				Cve202246704 *struct{} `json:"CVE-2022-46704,omitempty"`
				Cve202246705 *struct{} `json:"CVE-2022-46705,omitempty"`
				Cve202246706 *struct{} `json:"CVE-2022-46706,omitempty"`
				Cve202246707 *struct{} `json:"CVE-2022-46707,omitempty"`
				Cve202246708 *struct{} `json:"CVE-2022-46708,omitempty"`
				Cve202246709 *struct{} `json:"CVE-2022-46709,omitempty"`
				Cve202246710 *struct{} `json:"CVE-2022-46710,omitempty"`
				Cve202246712 *struct{} `json:"CVE-2022-46712,omitempty"`
				Cve202246713 *struct{} `json:"CVE-2022-46713,omitempty"`
				Cve202246716 *struct{} `json:"CVE-2022-46716,omitempty"`
				Cve202246718 *struct{} `json:"CVE-2022-46718,omitempty"`
				Cve202246720 *struct{} `json:"CVE-2022-46720,omitempty"`
				Cve202246721 *struct{} `json:"CVE-2022-46721,omitempty"`
				Cve202246722 *struct{} `json:"CVE-2022-46722,omitempty"`
				Cve202246723 *struct{} `json:"CVE-2022-46723,omitempty"`
				Cve202246725 *struct{} `json:"CVE-2022-46725,omitempty"`
				Cve202247915 *struct{} `json:"CVE-2022-47915,omitempty"`
				Cve202247965 *struct{} `json:"CVE-2022-47965,omitempty"`
				Cve202248503 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2022-48503,omitempty"`
				Cve202248504 *struct{} `json:"CVE-2022-48504,omitempty"`
				Cve202248505 *struct{} `json:"CVE-2022-48505,omitempty"`
				Cve202248554 *struct{} `json:"CVE-2022-48554,omitempty"`
				Cve202248575 *struct{} `json:"CVE-2022-48575,omitempty"`
				Cve202248577 *struct{} `json:"CVE-2022-48577,omitempty"`
				Cve202248578 *struct{} `json:"CVE-2022-48578,omitempty"`
				Cve202248610 *struct{} `json:"CVE-2022-48610,omitempty"`
				Cve202248618 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2022-48618,omitempty"`
				Cve202248683 *struct{} `json:"CVE-2022-48683,omitempty"`
				Cve20230049  *struct{} `json:"CVE-2023-0049,omitempty"`
				Cve20230051  *struct{} `json:"CVE-2023-0051,omitempty"`
				Cve20230054  *struct{} `json:"CVE-2023-0054,omitempty"`
				Cve20230288  *struct{} `json:"CVE-2023-0288,omitempty"`
				Cve20230433  *struct{} `json:"CVE-2023-0433,omitempty"`
				Cve20230512  *struct{} `json:"CVE-2023-0512,omitempty"`
				Cve20231801  *struct{} `json:"CVE-2023-1801,omitempty"`
				Cve20231916  *struct{} `json:"CVE-2023-1916,omitempty"`
				Cve202322809 *struct{} `json:"CVE-2023-22809,omitempty"`
				Cve202323493 *struct{} `json:"CVE-2023-23493,omitempty"`
				Cve202323495 *struct{} `json:"CVE-2023-23495,omitempty"`
				Cve202323496 *struct{} `json:"CVE-2023-23496,omitempty"`
				Cve202323497 *struct{} `json:"CVE-2023-23497,omitempty"`
				Cve202323498 *struct{} `json:"CVE-2023-23498,omitempty"`
				Cve202323499 *struct{} `json:"CVE-2023-23499,omitempty"`
				Cve202323500 *struct{} `json:"CVE-2023-23500,omitempty"`
				Cve202323501 *struct{} `json:"CVE-2023-23501,omitempty"`
				Cve202323502 *struct{} `json:"CVE-2023-23502,omitempty"`
				Cve202323503 *struct{} `json:"CVE-2023-23503,omitempty"`
				Cve202323504 *struct{} `json:"CVE-2023-23504,omitempty"`
				Cve202323505 *struct{} `json:"CVE-2023-23505,omitempty"`
				Cve202323506 *struct{} `json:"CVE-2023-23506,omitempty"`
				Cve202323507 *struct{} `json:"CVE-2023-23507,omitempty"`
				Cve202323508 *struct{} `json:"CVE-2023-23508,omitempty"`
				Cve202323510 *struct{} `json:"CVE-2023-23510,omitempty"`
				Cve202323511 *struct{} `json:"CVE-2023-23511,omitempty"`
				Cve202323512 *struct{} `json:"CVE-2023-23512,omitempty"`
				Cve202323513 *struct{} `json:"CVE-2023-23513,omitempty"`
				Cve202323514 *struct{} `json:"CVE-2023-23514,omitempty"`
				Cve202323516 *struct{} `json:"CVE-2023-23516,omitempty"`
				Cve202323517 *struct{} `json:"CVE-2023-23517,omitempty"`
				Cve202323518 *struct{} `json:"CVE-2023-23518,omitempty"`
				Cve202323519 *struct{} `json:"CVE-2023-23519,omitempty"`
				Cve202323520 *struct{} `json:"CVE-2023-23520,omitempty"`
				Cve202323522 *struct{} `json:"CVE-2023-23522,omitempty"`
				Cve202323523 *struct{} `json:"CVE-2023-23523,omitempty"`
				Cve202323524 *struct{} `json:"CVE-2023-23524,omitempty"`
				Cve202323525 *struct{} `json:"CVE-2023-23525,omitempty"`
				Cve202323526 *struct{} `json:"CVE-2023-23526,omitempty"`
				Cve202323527 *struct{} `json:"CVE-2023-23527,omitempty"`
				Cve202323529 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-23529,omitempty"`
				Cve202323530 *struct{} `json:"CVE-2023-23530,omitempty"`
				Cve202323531 *struct{} `json:"CVE-2023-23531,omitempty"`
				Cve202323532 *struct{} `json:"CVE-2023-23532,omitempty"`
				Cve202323533 *struct{} `json:"CVE-2023-23533,omitempty"`
				Cve202323534 *struct{} `json:"CVE-2023-23534,omitempty"`
				Cve202323535 *struct{} `json:"CVE-2023-23535,omitempty"`
				Cve202323536 *struct{} `json:"CVE-2023-23536,omitempty"`
				Cve202323537 *struct{} `json:"CVE-2023-23537,omitempty"`
				Cve202323538 *struct{} `json:"CVE-2023-23538,omitempty"`
				Cve202323539 *struct{} `json:"CVE-2023-23539,omitempty"`
				Cve202323540 *struct{} `json:"CVE-2023-23540,omitempty"`
				Cve202323542 *struct{} `json:"CVE-2023-23542,omitempty"`
				Cve202323543 *struct{} `json:"CVE-2023-23543,omitempty"`
				Cve20232426  *struct{} `json:"CVE-2023-2426,omitempty"`
				Cve20232609  *struct{} `json:"CVE-2023-2609,omitempty"`
				Cve20232610  *struct{} `json:"CVE-2023-2610,omitempty"`
				Cve202327043 *struct{} `json:"CVE-2023-27043,omitempty"`
				Cve202327928 *struct{} `json:"CVE-2023-27928,omitempty"`
				Cve202327929 *struct{} `json:"CVE-2023-27929,omitempty"`
				Cve202327930 *struct{} `json:"CVE-2023-27930,omitempty"`
				Cve202327931 *struct{} `json:"CVE-2023-27931,omitempty"`
				Cve202327932 *struct{} `json:"CVE-2023-27932,omitempty"`
				Cve202327933 *struct{} `json:"CVE-2023-27933,omitempty"`
				Cve202327934 *struct{} `json:"CVE-2023-27934,omitempty"`
				Cve202327935 *struct{} `json:"CVE-2023-27935,omitempty"`
				Cve202327936 *struct{} `json:"CVE-2023-27936,omitempty"`
				Cve202327937 *struct{} `json:"CVE-2023-27937,omitempty"`
				Cve202327939 *struct{} `json:"CVE-2023-27939,omitempty"`
				Cve202327940 *struct{} `json:"CVE-2023-27940,omitempty"`
				Cve202327941 *struct{} `json:"CVE-2023-27941,omitempty"`
				Cve202327942 *struct{} `json:"CVE-2023-27942,omitempty"`
				Cve202327943 *struct{} `json:"CVE-2023-27943,omitempty"`
				Cve202327944 *struct{} `json:"CVE-2023-27944,omitempty"`
				Cve202327945 *struct{} `json:"CVE-2023-27945,omitempty"`
				Cve202327946 *struct{} `json:"CVE-2023-27946,omitempty"`
				Cve202327947 *struct{} `json:"CVE-2023-27947,omitempty"`
				Cve202327948 *struct{} `json:"CVE-2023-27948,omitempty"`
				Cve202327949 *struct{} `json:"CVE-2023-27949,omitempty"`
				Cve202327950 *struct{} `json:"CVE-2023-27950,omitempty"`
				Cve202327951 *struct{} `json:"CVE-2023-27951,omitempty"`
				Cve202327952 *struct{} `json:"CVE-2023-27952,omitempty"`
				Cve202327953 *struct{} `json:"CVE-2023-27953,omitempty"`
				Cve202327954 *struct{} `json:"CVE-2023-27954,omitempty"`
				Cve202327955 *struct{} `json:"CVE-2023-27955,omitempty"`
				Cve202327956 *struct{} `json:"CVE-2023-27956,omitempty"`
				Cve202327957 *struct{} `json:"CVE-2023-27957,omitempty"`
				Cve202327958 *struct{} `json:"CVE-2023-27958,omitempty"`
				Cve202327961 *struct{} `json:"CVE-2023-27961,omitempty"`
				Cve202327962 *struct{} `json:"CVE-2023-27962,omitempty"`
				Cve202327963 *struct{} `json:"CVE-2023-27963,omitempty"`
				Cve202327966 *struct{} `json:"CVE-2023-27966,omitempty"`
				Cve202327968 *struct{} `json:"CVE-2023-27968,omitempty"`
				Cve202327969 *struct{} `json:"CVE-2023-27969,omitempty"`
				Cve202328178 *struct{} `json:"CVE-2023-28178,omitempty"`
				Cve202328179 *struct{} `json:"CVE-2023-28179,omitempty"`
				Cve202328180 *struct{} `json:"CVE-2023-28180,omitempty"`
				Cve202328181 *struct{} `json:"CVE-2023-28181,omitempty"`
				Cve202328182 *struct{} `json:"CVE-2023-28182,omitempty"`
				Cve202328185 *struct{} `json:"CVE-2023-28185,omitempty"`
				Cve202328187 *struct{} `json:"CVE-2023-28187,omitempty"`
				Cve202328188 *struct{} `json:"CVE-2023-28188,omitempty"`
				Cve202328189 *struct{} `json:"CVE-2023-28189,omitempty"`
				Cve202328190 *struct{} `json:"CVE-2023-28190,omitempty"`
				Cve202328191 *struct{} `json:"CVE-2023-28191,omitempty"`
				Cve202328192 *struct{} `json:"CVE-2023-28192,omitempty"`
				Cve202328195 *struct{} `json:"CVE-2023-28195,omitempty"`
				Cve202328197 *struct{} `json:"CVE-2023-28197,omitempty"`
				Cve202328198 *struct{} `json:"CVE-2023-28198,omitempty"`
				Cve202328199 *struct{} `json:"CVE-2023-28199,omitempty"`
				Cve202328200 *struct{} `json:"CVE-2023-28200,omitempty"`
				Cve202328201 *struct{} `json:"CVE-2023-28201,omitempty"`
				Cve202328202 *struct{} `json:"CVE-2023-28202,omitempty"`
				Cve202328204 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-28204,omitempty"`
				Cve202328205 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-28205,omitempty"`
				Cve202328206 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-28206,omitempty"`
				Cve202328207 *struct{} `json:"CVE-2023-28207,omitempty"`
				Cve202328208 *struct{} `json:"CVE-2023-28208,omitempty"`
				Cve202328209 *struct{} `json:"CVE-2023-28209,omitempty"`
				Cve202328210 *struct{} `json:"CVE-2023-28210,omitempty"`
				Cve202328211 *struct{} `json:"CVE-2023-28211,omitempty"`
				Cve202328212 *struct{} `json:"CVE-2023-28212,omitempty"`
				Cve202328213 *struct{} `json:"CVE-2023-28213,omitempty"`
				Cve202328214 *struct{} `json:"CVE-2023-28214,omitempty"`
				Cve202328215 *struct{} `json:"CVE-2023-28215,omitempty"`
				Cve202328319 *struct{} `json:"CVE-2023-28319,omitempty"`
				Cve202328320 *struct{} `json:"CVE-2023-28320,omitempty"`
				Cve202328321 *struct{} `json:"CVE-2023-28321,omitempty"`
				Cve202328322 *struct{} `json:"CVE-2023-28322,omitempty"`
				Cve202328826 *struct{} `json:"CVE-2023-28826,omitempty"`
				Cve202329469 *struct{} `json:"CVE-2023-29469,omitempty"`
				Cve202329491 *struct{} `json:"CVE-2023-29491,omitempty"`
				Cve202329497 *struct{} `json:"CVE-2023-29497,omitempty"`
				Cve20232953  *struct{} `json:"CVE-2023-2953,omitempty"`
				Cve202330774 *struct{} `json:"CVE-2023-30774,omitempty"`
				Cve202331484 *struct{} `json:"CVE-2023-31484,omitempty"`
				Cve202331486 *struct{} `json:"CVE-2023-31486,omitempty"`
				Cve202332352 *struct{} `json:"CVE-2023-32352,omitempty"`
				Cve202332355 *struct{} `json:"CVE-2023-32355,omitempty"`
				Cve202332356 *struct{} `json:"CVE-2023-32356,omitempty"`
				Cve202332357 *struct{} `json:"CVE-2023-32357,omitempty"`
				Cve202332358 *struct{} `json:"CVE-2023-32358,omitempty"`
				Cve202332359 *struct{} `json:"CVE-2023-32359,omitempty"`
				Cve202332360 *struct{} `json:"CVE-2023-32360,omitempty"`
				Cve202332361 *struct{} `json:"CVE-2023-32361,omitempty"`
				Cve202332362 *struct{} `json:"CVE-2023-32362,omitempty"`
				Cve202332363 *struct{} `json:"CVE-2023-32363,omitempty"`
				Cve202332364 *struct{} `json:"CVE-2023-32364,omitempty"`
				Cve202332366 *struct{} `json:"CVE-2023-32366,omitempty"`
				Cve202332367 *struct{} `json:"CVE-2023-32367,omitempty"`
				Cve202332368 *struct{} `json:"CVE-2023-32368,omitempty"`
				Cve202332369 *struct{} `json:"CVE-2023-32369,omitempty"`
				Cve202332370 *struct{} `json:"CVE-2023-32370,omitempty"`
				Cve202332371 *struct{} `json:"CVE-2023-32371,omitempty"`
				Cve202332372 *struct{} `json:"CVE-2023-32372,omitempty"`
				Cve202332373 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-32373,omitempty"`
				Cve202332375 *struct{} `json:"CVE-2023-32375,omitempty"`
				Cve202332376 *struct{} `json:"CVE-2023-32376,omitempty"`
				Cve202332377 *struct{} `json:"CVE-2023-32377,omitempty"`
				Cve202332378 *struct{} `json:"CVE-2023-32378,omitempty"`
				Cve202332379 *struct{} `json:"CVE-2023-32379,omitempty"`
				Cve202332380 *struct{} `json:"CVE-2023-32380,omitempty"`
				Cve202332381 *struct{} `json:"CVE-2023-32381,omitempty"`
				Cve202332382 *struct{} `json:"CVE-2023-32382,omitempty"`
				Cve202332383 *struct{} `json:"CVE-2023-32383,omitempty"`
				Cve202332384 *struct{} `json:"CVE-2023-32384,omitempty"`
				Cve202332385 *struct{} `json:"CVE-2023-32385,omitempty"`
				Cve202332386 *struct{} `json:"CVE-2023-32386,omitempty"`
				Cve202332387 *struct{} `json:"CVE-2023-32387,omitempty"`
				Cve202332388 *struct{} `json:"CVE-2023-32388,omitempty"`
				Cve202332389 *struct{} `json:"CVE-2023-32389,omitempty"`
				Cve202332390 *struct{} `json:"CVE-2023-32390,omitempty"`
				Cve202332391 *struct{} `json:"CVE-2023-32391,omitempty"`
				Cve202332392 *struct{} `json:"CVE-2023-32392,omitempty"`
				Cve202332393 *struct{} `json:"CVE-2023-32393,omitempty"`
				Cve202332394 *struct{} `json:"CVE-2023-32394,omitempty"`
				Cve202332395 *struct{} `json:"CVE-2023-32395,omitempty"`
				Cve202332396 *struct{} `json:"CVE-2023-32396,omitempty"`
				Cve202332397 *struct{} `json:"CVE-2023-32397,omitempty"`
				Cve202332398 *struct{} `json:"CVE-2023-32398,omitempty"`
				Cve202332399 *struct{} `json:"CVE-2023-32399,omitempty"`
				Cve202332400 *struct{} `json:"CVE-2023-32400,omitempty"`
				Cve202332401 *struct{} `json:"CVE-2023-32401,omitempty"`
				Cve202332402 *struct{} `json:"CVE-2023-32402,omitempty"`
				Cve202332403 *struct{} `json:"CVE-2023-32403,omitempty"`
				Cve202332404 *struct{} `json:"CVE-2023-32404,omitempty"`
				Cve202332405 *struct{} `json:"CVE-2023-32405,omitempty"`
				Cve202332407 *struct{} `json:"CVE-2023-32407,omitempty"`
				Cve202332408 *struct{} `json:"CVE-2023-32408,omitempty"`
				Cve202332409 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-32409,omitempty"`
				Cve202332410 *struct{} `json:"CVE-2023-32410,omitempty"`
				Cve202332411 *struct{} `json:"CVE-2023-32411,omitempty"`
				Cve202332412 *struct{} `json:"CVE-2023-32412,omitempty"`
				Cve202332413 *struct{} `json:"CVE-2023-32413,omitempty"`
				Cve202332414 *struct{} `json:"CVE-2023-32414,omitempty"`
				Cve202332415 *struct{} `json:"CVE-2023-32415,omitempty"`
				Cve202332416 *struct{} `json:"CVE-2023-32416,omitempty"`
				Cve202332417 *struct{} `json:"CVE-2023-32417,omitempty"`
				Cve202332418 *struct{} `json:"CVE-2023-32418,omitempty"`
				Cve202332420 *struct{} `json:"CVE-2023-32420,omitempty"`
				Cve202332421 *struct{} `json:"CVE-2023-32421,omitempty"`
				Cve202332422 *struct{} `json:"CVE-2023-32422,omitempty"`
				Cve202332423 *struct{} `json:"CVE-2023-32423,omitempty"`
				Cve202332426 *struct{} `json:"CVE-2023-32426,omitempty"`
				Cve202332428 *struct{} `json:"CVE-2023-32428,omitempty"`
				Cve202332429 *struct{} `json:"CVE-2023-32429,omitempty"`
				Cve202332432 *struct{} `json:"CVE-2023-32432,omitempty"`
				Cve202332433 *struct{} `json:"CVE-2023-32433,omitempty"`
				Cve202332434 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-32434,omitempty"`
				Cve202332435 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-32435,omitempty"`
				Cve202332436 *struct{} `json:"CVE-2023-32436,omitempty"`
				Cve202332437 *struct{} `json:"CVE-2023-32437,omitempty"`
				Cve202332438 *struct{} `json:"CVE-2023-32438,omitempty"`
				Cve202332439 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-32439,omitempty"`
				Cve202332441 *struct{} `json:"CVE-2023-32441,omitempty"`
				Cve202332442 *struct{} `json:"CVE-2023-32442,omitempty"`
				Cve202332443 *struct{} `json:"CVE-2023-32443,omitempty"`
				Cve202332444 *struct{} `json:"CVE-2023-32444,omitempty"`
				Cve202332445 *struct{} `json:"CVE-2023-32445,omitempty"`
				Cve202332654 *struct{} `json:"CVE-2023-32654,omitempty"`
				Cve202332734 *struct{} `json:"CVE-2023-32734,omitempty"`
				Cve202334241 *struct{} `json:"CVE-2023-34241,omitempty"`
				Cve202334352 *struct{} `json:"CVE-2023-34352,omitempty"`
				Cve202334425 *struct{} `json:"CVE-2023-34425,omitempty"`
				Cve202335074 *struct{} `json:"CVE-2023-35074,omitempty"`
				Cve202335983 *struct{} `json:"CVE-2023-35983,omitempty"`
				Cve202335984 *struct{} `json:"CVE-2023-35984,omitempty"`
				Cve202335990 *struct{} `json:"CVE-2023-35990,omitempty"`
				Cve202335993 *struct{} `json:"CVE-2023-35993,omitempty"`
				Cve20233618  *struct{} `json:"CVE-2023-3618,omitempty"`
				Cve202336191 *struct{} `json:"CVE-2023-36191,omitempty"`
				Cve202336495 *struct{} `json:"CVE-2023-36495,omitempty"`
				Cve202336854 *struct{} `json:"CVE-2023-36854,omitempty"`
				Cve202336862 *struct{} `json:"CVE-2023-36862,omitempty"`
				Cve202337285 *struct{} `json:"CVE-2023-37285,omitempty"`
				Cve202337448 *struct{} `json:"CVE-2023-37448,omitempty"`
				Cve202337450 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-37450,omitempty"`
				Cve202338039 *struct{} `json:"CVE-2023-38039,omitempty"`
				Cve202338133 *struct{} `json:"CVE-2023-38133,omitempty"`
				Cve202338258 *struct{} `json:"CVE-2023-38258,omitempty"`
				Cve202338259 *struct{} `json:"CVE-2023-38259,omitempty"`
				Cve202338261 *struct{} `json:"CVE-2023-38261,omitempty"`
				Cve202338403 *struct{} `json:"CVE-2023-38403,omitempty"`
				Cve202338408 *struct{} `json:"CVE-2023-38408,omitempty"`
				Cve202338410 *struct{} `json:"CVE-2023-38410,omitempty"`
				Cve202338421 *struct{} `json:"CVE-2023-38421,omitempty"`
				Cve202338424 *struct{} `json:"CVE-2023-38424,omitempty"`
				Cve202338425 *struct{} `json:"CVE-2023-38425,omitempty"`
				Cve202338545 *struct{} `json:"CVE-2023-38545,omitempty"`
				Cve202338546 *struct{} `json:"CVE-2023-38546,omitempty"`
				Cve202338564 *struct{} `json:"CVE-2023-38564,omitempty"`
				Cve202338565 *struct{} `json:"CVE-2023-38565,omitempty"`
				Cve202338571 *struct{} `json:"CVE-2023-38571,omitempty"`
				Cve202338572 *struct{} `json:"CVE-2023-38572,omitempty"`
				Cve202338580 *struct{} `json:"CVE-2023-38580,omitempty"`
				Cve202338586 *struct{} `json:"CVE-2023-38586,omitempty"`
				Cve202338590 *struct{} `json:"CVE-2023-38590,omitempty"`
				Cve202338592 *struct{} `json:"CVE-2023-38592,omitempty"`
				Cve202338593 *struct{} `json:"CVE-2023-38593,omitempty"`
				Cve202338594 *struct{} `json:"CVE-2023-38594,omitempty"`
				Cve202338595 *struct{} `json:"CVE-2023-38595,omitempty"`
				Cve202338596 *struct{} `json:"CVE-2023-38596,omitempty"`
				Cve202338597 *struct{} `json:"CVE-2023-38597,omitempty"`
				Cve202338598 *struct{} `json:"CVE-2023-38598,omitempty"`
				Cve202338599 *struct{} `json:"CVE-2023-38599,omitempty"`
				Cve202338600 *struct{} `json:"CVE-2023-38600,omitempty"`
				Cve202338601 *struct{} `json:"CVE-2023-38601,omitempty"`
				Cve202338602 *struct{} `json:"CVE-2023-38602,omitempty"`
				Cve202338603 *struct{} `json:"CVE-2023-38603,omitempty"`
				Cve202338604 *struct{} `json:"CVE-2023-38604,omitempty"`
				Cve202338605 *struct{} `json:"CVE-2023-38605,omitempty"`
				Cve202338606 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-38606,omitempty"`
				Cve202338607 *struct{} `json:"CVE-2023-38607,omitempty"`
				Cve202338608 *struct{} `json:"CVE-2023-38608,omitempty"`
				Cve202338609 *struct{} `json:"CVE-2023-38609,omitempty"`
				Cve202338610 *struct{} `json:"CVE-2023-38610,omitempty"`
				Cve202338611 *struct{} `json:"CVE-2023-38611,omitempty"`
				Cve202338612 *struct{} `json:"CVE-2023-38612,omitempty"`
				Cve202338614 *struct{} `json:"CVE-2023-38614,omitempty"`
				Cve202338615 *struct{} `json:"CVE-2023-38615,omitempty"`
				Cve202338616 *struct{} `json:"CVE-2023-38616,omitempty"`
				Cve202338709 *struct{} `json:"CVE-2023-38709,omitempty"`
				Cve202339233 *struct{} `json:"CVE-2023-39233,omitempty"`
				Cve202339434 *struct{} `json:"CVE-2023-39434,omitempty"`
				Cve202340383 *struct{} `json:"CVE-2023-40383,omitempty"`
				Cve202340384 *struct{} `json:"CVE-2023-40384,omitempty"`
				Cve202340385 *struct{} `json:"CVE-2023-40385,omitempty"`
				Cve202340386 *struct{} `json:"CVE-2023-40386,omitempty"`
				Cve202340388 *struct{} `json:"CVE-2023-40388,omitempty"`
				Cve202340389 *struct{} `json:"CVE-2023-40389,omitempty"`
				Cve202340390 *struct{} `json:"CVE-2023-40390,omitempty"`
				Cve202340391 *struct{} `json:"CVE-2023-40391,omitempty"`
				Cve202340392 *struct{} `json:"CVE-2023-40392,omitempty"`
				Cve202340393 *struct{} `json:"CVE-2023-40393,omitempty"`
				Cve202340395 *struct{} `json:"CVE-2023-40395,omitempty"`
				Cve202340396 *struct{} `json:"CVE-2023-40396,omitempty"`
				Cve202340397 *struct{} `json:"CVE-2023-40397,omitempty"`
				Cve202340398 *struct{} `json:"CVE-2023-40398,omitempty"`
				Cve202340399 *struct{} `json:"CVE-2023-40399,omitempty"`
				Cve202340400 *struct{} `json:"CVE-2023-40400,omitempty"`
				Cve202340401 *struct{} `json:"CVE-2023-40401,omitempty"`
				Cve202340402 *struct{} `json:"CVE-2023-40402,omitempty"`
				Cve202340403 *struct{} `json:"CVE-2023-40403,omitempty"`
				Cve202340404 *struct{} `json:"CVE-2023-40404,omitempty"`
				Cve202340405 *struct{} `json:"CVE-2023-40405,omitempty"`
				Cve202340406 *struct{} `json:"CVE-2023-40406,omitempty"`
				Cve202340407 *struct{} `json:"CVE-2023-40407,omitempty"`
				Cve202340408 *struct{} `json:"CVE-2023-40408,omitempty"`
				Cve202340409 *struct{} `json:"CVE-2023-40409,omitempty"`
				Cve202340410 *struct{} `json:"CVE-2023-40410,omitempty"`
				Cve202340411 *struct{} `json:"CVE-2023-40411,omitempty"`
				Cve202340412 *struct{} `json:"CVE-2023-40412,omitempty"`
				Cve202340413 *struct{} `json:"CVE-2023-40413,omitempty"`
				Cve202340414 *struct{} `json:"CVE-2023-40414,omitempty"`
				Cve202340416 *struct{} `json:"CVE-2023-40416,omitempty"`
				Cve202340417 *struct{} `json:"CVE-2023-40417,omitempty"`
				Cve202340420 *struct{} `json:"CVE-2023-40420,omitempty"`
				Cve202340421 *struct{} `json:"CVE-2023-40421,omitempty"`
				Cve202340422 *struct{} `json:"CVE-2023-40422,omitempty"`
				Cve202340423 *struct{} `json:"CVE-2023-40423,omitempty"`
				Cve202340424 *struct{} `json:"CVE-2023-40424,omitempty"`
				Cve202340425 *struct{} `json:"CVE-2023-40425,omitempty"`
				Cve202340426 *struct{} `json:"CVE-2023-40426,omitempty"`
				Cve202340427 *struct{} `json:"CVE-2023-40427,omitempty"`
				Cve202340429 *struct{} `json:"CVE-2023-40429,omitempty"`
				Cve202340430 *struct{} `json:"CVE-2023-40430,omitempty"`
				Cve202340432 *struct{} `json:"CVE-2023-40432,omitempty"`
				Cve202340433 *struct{} `json:"CVE-2023-40433,omitempty"`
				Cve202340434 *struct{} `json:"CVE-2023-40434,omitempty"`
				Cve202340436 *struct{} `json:"CVE-2023-40436,omitempty"`
				Cve202340437 *struct{} `json:"CVE-2023-40437,omitempty"`
				Cve202340438 *struct{} `json:"CVE-2023-40438,omitempty"`
				Cve202340439 *struct{} `json:"CVE-2023-40439,omitempty"`
				Cve202340440 *struct{} `json:"CVE-2023-40440,omitempty"`
				Cve202340441 *struct{} `json:"CVE-2023-40441,omitempty"`
				Cve202340442 *struct{} `json:"CVE-2023-40442,omitempty"`
				Cve202340443 *struct{} `json:"CVE-2023-40443,omitempty"`
				Cve202340444 *struct{} `json:"CVE-2023-40444,omitempty"`
				Cve202340446 *struct{} `json:"CVE-2023-40446,omitempty"`
				Cve202340447 *struct{} `json:"CVE-2023-40447,omitempty"`
				Cve202340448 *struct{} `json:"CVE-2023-40448,omitempty"`
				Cve202340449 *struct{} `json:"CVE-2023-40449,omitempty"`
				Cve202340450 *struct{} `json:"CVE-2023-40450,omitempty"`
				Cve202340452 *struct{} `json:"CVE-2023-40452,omitempty"`
				Cve202340454 *struct{} `json:"CVE-2023-40454,omitempty"`
				Cve202340455 *struct{} `json:"CVE-2023-40455,omitempty"`
				Cve202340528 *struct{} `json:"CVE-2023-40528,omitempty"`
				Cve202340541 *struct{} `json:"CVE-2023-40541,omitempty"`
				Cve202341060 *struct{} `json:"CVE-2023-41060,omitempty"`
				Cve202341063 *struct{} `json:"CVE-2023-41063,omitempty"`
				Cve202341064 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-41064,omitempty"`
				Cve202341065 *struct{} `json:"CVE-2023-41065,omitempty"`
				Cve202341066 *struct{} `json:"CVE-2023-41066,omitempty"`
				Cve202341067 *struct{} `json:"CVE-2023-41067,omitempty"`
				Cve202341070 *struct{} `json:"CVE-2023-41070,omitempty"`
				Cve202341071 *struct{} `json:"CVE-2023-41071,omitempty"`
				Cve202341072 *struct{} `json:"CVE-2023-41072,omitempty"`
				Cve202341073 *struct{} `json:"CVE-2023-41073,omitempty"`
				Cve202341074 *struct{} `json:"CVE-2023-41074,omitempty"`
				Cve202341075 *struct{} `json:"CVE-2023-41075,omitempty"`
				Cve202341076 *struct{} `json:"CVE-2023-41076,omitempty"`
				Cve202341077 *struct{} `json:"CVE-2023-41077,omitempty"`
				Cve202341078 *struct{} `json:"CVE-2023-41078,omitempty"`
				Cve202341079 *struct{} `json:"CVE-2023-41079,omitempty"`
				Cve202341232 *struct{} `json:"CVE-2023-41232,omitempty"`
				Cve202341254 *struct{} `json:"CVE-2023-41254,omitempty"`
				Cve202341968 *struct{} `json:"CVE-2023-41968,omitempty"`
				Cve202341975 *struct{} `json:"CVE-2023-41975,omitempty"`
				Cve202341976 *struct{} `json:"CVE-2023-41976,omitempty"`
				Cve202341977 *struct{} `json:"CVE-2023-41977,omitempty"`
				Cve202341979 *struct{} `json:"CVE-2023-41979,omitempty"`
				Cve202341980 *struct{} `json:"CVE-2023-41980,omitempty"`
				Cve202341981 *struct{} `json:"CVE-2023-41981,omitempty"`
				Cve202341982 *struct{} `json:"CVE-2023-41982,omitempty"`
				Cve202341983 *struct{} `json:"CVE-2023-41983,omitempty"`
				Cve202341984 *struct{} `json:"CVE-2023-41984,omitempty"`
				Cve202341986 *struct{} `json:"CVE-2023-41986,omitempty"`
				Cve202341987 *struct{} `json:"CVE-2023-41987,omitempty"`
				Cve202341988 *struct{} `json:"CVE-2023-41988,omitempty"`
				Cve202341989 *struct{} `json:"CVE-2023-41989,omitempty"`
				Cve202341990 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-41990,omitempty"`
				Cve202341991 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-41991,omitempty"`
				Cve202341992 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-41992,omitempty"`
				Cve202341993 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-41993,omitempty"`
				Cve202341994 *struct{} `json:"CVE-2023-41994,omitempty"`
				Cve202341995 *struct{} `json:"CVE-2023-41995,omitempty"`
				Cve202341996 *struct{} `json:"CVE-2023-41996,omitempty"`
				Cve202341997 *struct{} `json:"CVE-2023-41997,omitempty"`
				Cve202342438 *struct{} `json:"CVE-2023-42438,omitempty"`
				Cve202342823 *struct{} `json:"CVE-2023-42823,omitempty"`
				Cve202342826 *struct{} `json:"CVE-2023-42826,omitempty"`
				Cve202342828 *struct{} `json:"CVE-2023-42828,omitempty"`
				Cve202342829 *struct{} `json:"CVE-2023-42829,omitempty"`
				Cve202342830 *struct{} `json:"CVE-2023-42830,omitempty"`
				Cve202342831 *struct{} `json:"CVE-2023-42831,omitempty"`
				Cve202342832 *struct{} `json:"CVE-2023-42832,omitempty"`
				Cve202342833 *struct{} `json:"CVE-2023-42833,omitempty"`
				Cve202342834 *struct{} `json:"CVE-2023-42834,omitempty"`
				Cve202342835 *struct{} `json:"CVE-2023-42835,omitempty"`
				Cve202342836 *struct{} `json:"CVE-2023-42836,omitempty"`
				Cve202342838 *struct{} `json:"CVE-2023-42838,omitempty"`
				Cve202342839 *struct{} `json:"CVE-2023-42839,omitempty"`
				Cve202342840 *struct{} `json:"CVE-2023-42840,omitempty"`
				Cve202342841 *struct{} `json:"CVE-2023-42841,omitempty"`
				Cve202342842 *struct{} `json:"CVE-2023-42842,omitempty"`
				Cve202342843 *struct{} `json:"CVE-2023-42843,omitempty"`
				Cve202342844 *struct{} `json:"CVE-2023-42844,omitempty"`
				Cve202342845 *struct{} `json:"CVE-2023-42845,omitempty"`
				Cve202342847 *struct{} `json:"CVE-2023-42847,omitempty"`
				Cve202342848 *struct{} `json:"CVE-2023-42848,omitempty"`
				Cve202342849 *struct{} `json:"CVE-2023-42849,omitempty"`
				Cve202342850 *struct{} `json:"CVE-2023-42850,omitempty"`
				Cve202342852 *struct{} `json:"CVE-2023-42852,omitempty"`
				Cve202342853 *struct{} `json:"CVE-2023-42853,omitempty"`
				Cve202342854 *struct{} `json:"CVE-2023-42854,omitempty"`
				Cve202342856 *struct{} `json:"CVE-2023-42856,omitempty"`
				Cve202342857 *struct{} `json:"CVE-2023-42857,omitempty"`
				Cve202342858 *struct{} `json:"CVE-2023-42858,omitempty"`
				Cve202342859 *struct{} `json:"CVE-2023-42859,omitempty"`
				Cve202342860 *struct{} `json:"CVE-2023-42860,omitempty"`
				Cve202342861 *struct{} `json:"CVE-2023-42861,omitempty"`
				Cve202342862 *struct{} `json:"CVE-2023-42862,omitempty"`
				Cve202342865 *struct{} `json:"CVE-2023-42865,omitempty"`
				Cve202342866 *struct{} `json:"CVE-2023-42866,omitempty"`
				Cve202342869 *struct{} `json:"CVE-2023-42869,omitempty"`
				Cve202342870 *struct{} `json:"CVE-2023-42870,omitempty"`
				Cve202342871 *struct{} `json:"CVE-2023-42871,omitempty"`
				Cve202342872 *struct{} `json:"CVE-2023-42872,omitempty"`
				Cve202342873 *struct{} `json:"CVE-2023-42873,omitempty"`
				Cve202342874 *struct{} `json:"CVE-2023-42874,omitempty"`
				Cve202342875 *struct{} `json:"CVE-2023-42875,omitempty"`
				Cve202342876 *struct{} `json:"CVE-2023-42876,omitempty"`
				Cve202342877 *struct{} `json:"CVE-2023-42877,omitempty"`
				Cve202342878 *struct{} `json:"CVE-2023-42878,omitempty"`
				Cve202342881 *struct{} `json:"CVE-2023-42881,omitempty"`
				Cve202342882 *struct{} `json:"CVE-2023-42882,omitempty"`
				Cve202342883 *struct{} `json:"CVE-2023-42883,omitempty"`
				Cve202342884 *struct{} `json:"CVE-2023-42884,omitempty"`
				Cve202342886 *struct{} `json:"CVE-2023-42886,omitempty"`
				Cve202342887 *struct{} `json:"CVE-2023-42887,omitempty"`
				Cve202342888 *struct{} `json:"CVE-2023-42888,omitempty"`
				Cve202342889 *struct{} `json:"CVE-2023-42889,omitempty"`
				Cve202342890 *struct{} `json:"CVE-2023-42890,omitempty"`
				Cve202342891 *struct{} `json:"CVE-2023-42891,omitempty"`
				Cve202342892 *struct{} `json:"CVE-2023-42892,omitempty"`
				Cve202342893 *struct{} `json:"CVE-2023-42893,omitempty"`
				Cve202342894 *struct{} `json:"CVE-2023-42894,omitempty"`
				Cve202342896 *struct{} `json:"CVE-2023-42896,omitempty"`
				Cve202342898 *struct{} `json:"CVE-2023-42898,omitempty"`
				Cve202342899 *struct{} `json:"CVE-2023-42899,omitempty"`
				Cve202342900 *struct{} `json:"CVE-2023-42900,omitempty"`
				Cve202342901 *struct{} `json:"CVE-2023-42901,omitempty"`
				Cve202342902 *struct{} `json:"CVE-2023-42902,omitempty"`
				Cve202342903 *struct{} `json:"CVE-2023-42903,omitempty"`
				Cve202342904 *struct{} `json:"CVE-2023-42904,omitempty"`
				Cve202342905 *struct{} `json:"CVE-2023-42905,omitempty"`
				Cve202342906 *struct{} `json:"CVE-2023-42906,omitempty"`
				Cve202342907 *struct{} `json:"CVE-2023-42907,omitempty"`
				Cve202342908 *struct{} `json:"CVE-2023-42908,omitempty"`
				Cve202342909 *struct{} `json:"CVE-2023-42909,omitempty"`
				Cve202342910 *struct{} `json:"CVE-2023-42910,omitempty"`
				Cve202342911 *struct{} `json:"CVE-2023-42911,omitempty"`
				Cve202342912 *struct{} `json:"CVE-2023-42912,omitempty"`
				Cve202342913 *struct{} `json:"CVE-2023-42913,omitempty"`
				Cve202342914 *struct{} `json:"CVE-2023-42914,omitempty"`
				Cve202342916 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-42916,omitempty"`
				Cve202342917 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2023-42917,omitempty"`
				Cve202342918 *struct{} `json:"CVE-2023-42918,omitempty"`
				Cve202342919 *struct{} `json:"CVE-2023-42919,omitempty"`
				Cve202342922 *struct{} `json:"CVE-2023-42922,omitempty"`
				Cve202342924 *struct{} `json:"CVE-2023-42924,omitempty"`
				Cve202342925 *struct{} `json:"CVE-2023-42925,omitempty"`
				Cve202342926 *struct{} `json:"CVE-2023-42926,omitempty"`
				Cve202342929 *struct{} `json:"CVE-2023-42929,omitempty"`
				Cve202342930 *struct{} `json:"CVE-2023-42930,omitempty"`
				Cve202342931 *struct{} `json:"CVE-2023-42931,omitempty"`
				Cve202342932 *struct{} `json:"CVE-2023-42932,omitempty"`
				Cve202342933 *struct{} `json:"CVE-2023-42933,omitempty"`
				Cve202342934 *struct{} `json:"CVE-2023-42934,omitempty"`
				Cve202342935 *struct{} `json:"CVE-2023-42935,omitempty"`
				Cve202342936 *struct{} `json:"CVE-2023-42936,omitempty"`
				Cve202342937 *struct{} `json:"CVE-2023-42937,omitempty"`
				Cve202342940 *struct{} `json:"CVE-2023-42940,omitempty"`
				Cve202342942 *struct{} `json:"CVE-2023-42942,omitempty"`
				Cve202342943 *struct{} `json:"CVE-2023-42943,omitempty"`
				Cve202342945 *struct{} `json:"CVE-2023-42945,omitempty"`
				Cve202342946 *struct{} `json:"CVE-2023-42946,omitempty"`
				Cve202342947 *struct{} `json:"CVE-2023-42947,omitempty"`
				Cve202342948 *struct{} `json:"CVE-2023-42948,omitempty"`
				Cve202342949 *struct{} `json:"CVE-2023-42949,omitempty"`
				Cve202342950 *struct{} `json:"CVE-2023-42950,omitempty"`
				Cve202342952 *struct{} `json:"CVE-2023-42952,omitempty"`
				Cve202342953 *struct{} `json:"CVE-2023-42953,omitempty"`
				Cve202342956 *struct{} `json:"CVE-2023-42956,omitempty"`
				Cve202342957 *struct{} `json:"CVE-2023-42957,omitempty"`
				Cve202342958 *struct{} `json:"CVE-2023-42958,omitempty"`
				Cve202342959 *struct{} `json:"CVE-2023-42959,omitempty"`
				Cve202342961 *struct{} `json:"CVE-2023-42961,omitempty"`
				Cve202342969 *struct{} `json:"CVE-2023-42969,omitempty"`
				Cve202342970 *struct{} `json:"CVE-2023-42970,omitempty"`
				Cve202342974 *struct{} `json:"CVE-2023-42974,omitempty"`
				Cve202342977 *struct{} `json:"CVE-2023-42977,omitempty"`
				Cve202342981 *struct{} `json:"CVE-2023-42981,omitempty"`
				Cve202342982 *struct{} `json:"CVE-2023-42982,omitempty"`
				Cve202342983 *struct{} `json:"CVE-2023-42983,omitempty"`
				Cve202343000 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2023-43000,omitempty"`
				Cve202343010 *struct{} `json:"CVE-2023-43010,omitempty"`
				Cve20234504  *struct{} `json:"CVE-2023-4504,omitempty"`
				Cve202345866 *struct{} `json:"CVE-2023-45866,omitempty"`
				Cve202347100 *struct{} `json:"CVE-2023-47100,omitempty"`
				Cve20234733  *struct{} `json:"CVE-2023-4733,omitempty"`
				Cve20234734  *struct{} `json:"CVE-2023-4734,omitempty"`
				Cve20234735  *struct{} `json:"CVE-2023-4735,omitempty"`
				Cve20234736  *struct{} `json:"CVE-2023-4736,omitempty"`
				Cve20234738  *struct{} `json:"CVE-2023-4738,omitempty"`
				Cve20234750  *struct{} `json:"CVE-2023-4750,omitempty"`
				Cve20234751  *struct{} `json:"CVE-2023-4751,omitempty"`
				Cve20234752  *struct{} `json:"CVE-2023-4752,omitempty"`
				Cve20234781  *struct{} `json:"CVE-2023-4781,omitempty"`
				Cve202348795 *struct{} `json:"CVE-2023-48795,omitempty"`
				Cve202351384 *struct{} `json:"CVE-2023-51384,omitempty"`
				Cve202351385 *struct{} `json:"CVE-2023-51385,omitempty"`
				Cve202352356 *struct{} `json:"CVE-2023-52356,omitempty"`
				Cve20235344  *struct{} `json:"CVE-2023-5344,omitempty"`
				Cve20235841  *struct{} `json:"CVE-2023-5841,omitempty"`
				Cve20236277  *struct{} `json:"CVE-2023-6277,omitempty"`
				Cve20240258  *struct{} `json:"CVE-2024-0258,omitempty"`
				Cve20241580  *struct{} `json:"CVE-2024-1580,omitempty"`
				Cve20242004  *struct{} `json:"CVE-2024-2004,omitempty"`
				Cve202423201 *struct{} `json:"CVE-2024-23201,omitempty"`
				Cve202423203 *struct{} `json:"CVE-2024-23203,omitempty"`
				Cve202423204 *struct{} `json:"CVE-2024-23204,omitempty"`
				Cve202423205 *struct{} `json:"CVE-2024-23205,omitempty"`
				Cve202423206 *struct{} `json:"CVE-2024-23206,omitempty"`
				Cve202423207 *struct{} `json:"CVE-2024-23207,omitempty"`
				Cve202423208 *struct{} `json:"CVE-2024-23208,omitempty"`
				Cve202423209 *struct{} `json:"CVE-2024-23209,omitempty"`
				Cve202423210 *struct{} `json:"CVE-2024-23210,omitempty"`
				Cve202423211 *struct{} `json:"CVE-2024-23211,omitempty"`
				Cve202423212 *struct{} `json:"CVE-2024-23212,omitempty"`
				Cve202423213 *struct{} `json:"CVE-2024-23213,omitempty"`
				Cve202423214 *struct{} `json:"CVE-2024-23214,omitempty"`
				Cve202423215 *struct{} `json:"CVE-2024-23215,omitempty"`
				Cve202423216 *struct{} `json:"CVE-2024-23216,omitempty"`
				Cve202423217 *struct{} `json:"CVE-2024-23217,omitempty"`
				Cve202423218 *struct{} `json:"CVE-2024-23218,omitempty"`
				Cve202423222 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2024-23222,omitempty"`
				Cve202423223 *struct{} `json:"CVE-2024-23223,omitempty"`
				Cve202423224 *struct{} `json:"CVE-2024-23224,omitempty"`
				Cve202423225 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2024-23225,omitempty"`
				Cve202423226 *struct{} `json:"CVE-2024-23226,omitempty"`
				Cve202423227 *struct{} `json:"CVE-2024-23227,omitempty"`
				Cve202423229 *struct{} `json:"CVE-2024-23229,omitempty"`
				Cve202423230 *struct{} `json:"CVE-2024-23230,omitempty"`
				Cve202423231 *struct{} `json:"CVE-2024-23231,omitempty"`
				Cve202423232 *struct{} `json:"CVE-2024-23232,omitempty"`
				Cve202423233 *struct{} `json:"CVE-2024-23233,omitempty"`
				Cve202423234 *struct{} `json:"CVE-2024-23234,omitempty"`
				Cve202423235 *struct{} `json:"CVE-2024-23235,omitempty"`
				Cve202423236 *struct{} `json:"CVE-2024-23236,omitempty"`
				Cve202423237 *struct{} `json:"CVE-2024-23237,omitempty"`
				Cve202423238 *struct{} `json:"CVE-2024-23238,omitempty"`
				Cve202423239 *struct{} `json:"CVE-2024-23239,omitempty"`
				Cve202423241 *struct{} `json:"CVE-2024-23241,omitempty"`
				Cve202423242 *struct{} `json:"CVE-2024-23242,omitempty"`
				Cve202423244 *struct{} `json:"CVE-2024-23244,omitempty"`
				Cve202423245 *struct{} `json:"CVE-2024-23245,omitempty"`
				Cve202423246 *struct{} `json:"CVE-2024-23246,omitempty"`
				Cve202423247 *struct{} `json:"CVE-2024-23247,omitempty"`
				Cve202423248 *struct{} `json:"CVE-2024-23248,omitempty"`
				Cve202423249 *struct{} `json:"CVE-2024-23249,omitempty"`
				Cve202423250 *struct{} `json:"CVE-2024-23250,omitempty"`
				Cve202423251 *struct{} `json:"CVE-2024-23251,omitempty"`
				Cve202423253 *struct{} `json:"CVE-2024-23253,omitempty"`
				Cve202423254 *struct{} `json:"CVE-2024-23254,omitempty"`
				Cve202423255 *struct{} `json:"CVE-2024-23255,omitempty"`
				Cve202423257 *struct{} `json:"CVE-2024-23257,omitempty"`
				Cve202423258 *struct{} `json:"CVE-2024-23258,omitempty"`
				Cve202423259 *struct{} `json:"CVE-2024-23259,omitempty"`
				Cve202423260 *struct{} `json:"CVE-2024-23260,omitempty"`
				Cve202423261 *struct{} `json:"CVE-2024-23261,omitempty"`
				Cve202423263 *struct{} `json:"CVE-2024-23263,omitempty"`
				Cve202423264 *struct{} `json:"CVE-2024-23264,omitempty"`
				Cve202423265 *struct{} `json:"CVE-2024-23265,omitempty"`
				Cve202423266 *struct{} `json:"CVE-2024-23266,omitempty"`
				Cve202423267 *struct{} `json:"CVE-2024-23267,omitempty"`
				Cve202423268 *struct{} `json:"CVE-2024-23268,omitempty"`
				Cve202423269 *struct{} `json:"CVE-2024-23269,omitempty"`
				Cve202423270 *struct{} `json:"CVE-2024-23270,omitempty"`
				Cve202423271 *struct{} `json:"CVE-2024-23271,omitempty"`
				Cve202423272 *struct{} `json:"CVE-2024-23272,omitempty"`
				Cve202423273 *struct{} `json:"CVE-2024-23273,omitempty"`
				Cve202423274 *struct{} `json:"CVE-2024-23274,omitempty"`
				Cve202423275 *struct{} `json:"CVE-2024-23275,omitempty"`
				Cve202423276 *struct{} `json:"CVE-2024-23276,omitempty"`
				Cve202423277 *struct{} `json:"CVE-2024-23277,omitempty"`
				Cve202423278 *struct{} `json:"CVE-2024-23278,omitempty"`
				Cve202423279 *struct{} `json:"CVE-2024-23279,omitempty"`
				Cve202423280 *struct{} `json:"CVE-2024-23280,omitempty"`
				Cve202423281 *struct{} `json:"CVE-2024-23281,omitempty"`
				Cve202423282 *struct{} `json:"CVE-2024-23282,omitempty"`
				Cve202423283 *struct{} `json:"CVE-2024-23283,omitempty"`
				Cve202423284 *struct{} `json:"CVE-2024-23284,omitempty"`
				Cve202423285 *struct{} `json:"CVE-2024-23285,omitempty"`
				Cve202423286 *struct{} `json:"CVE-2024-23286,omitempty"`
				Cve202423287 *struct{} `json:"CVE-2024-23287,omitempty"`
				Cve202423288 *struct{} `json:"CVE-2024-23288,omitempty"`
				Cve202423289 *struct{} `json:"CVE-2024-23289,omitempty"`
				Cve202423290 *struct{} `json:"CVE-2024-23290,omitempty"`
				Cve202423291 *struct{} `json:"CVE-2024-23291,omitempty"`
				Cve202423292 *struct{} `json:"CVE-2024-23292,omitempty"`
				Cve202423293 *struct{} `json:"CVE-2024-23293,omitempty"`
				Cve202423294 *struct{} `json:"CVE-2024-23294,omitempty"`
				Cve202423296 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2024-23296,omitempty"`
				Cve202423299 *struct{} `json:"CVE-2024-23299,omitempty"`
				Cve20242379  *struct{} `json:"CVE-2024-2379,omitempty"`
				Cve20242398  *struct{} `json:"CVE-2024-2398,omitempty"`
				Cve20242466  *struct{} `json:"CVE-2024-2466,omitempty"`
				Cve202424795 *struct{} `json:"CVE-2024-24795,omitempty"`
				Cve202427280 *struct{} `json:"CVE-2024-27280,omitempty"`
				Cve202427316 *struct{} `json:"CVE-2024-27316,omitempty"`
				Cve202427789 *struct{} `json:"CVE-2024-27789,omitempty"`
				Cve202427791 *struct{} `json:"CVE-2024-27791,omitempty"`
				Cve202427792 *struct{} `json:"CVE-2024-27792,omitempty"`
				Cve202427795 *struct{} `json:"CVE-2024-27795,omitempty"`
				Cve202427796 *struct{} `json:"CVE-2024-27796,omitempty"`
				Cve202427798 *struct{} `json:"CVE-2024-27798,omitempty"`
				Cve202427799 *struct{} `json:"CVE-2024-27799,omitempty"`
				Cve202427800 *struct{} `json:"CVE-2024-27800,omitempty"`
				Cve202427801 *struct{} `json:"CVE-2024-27801,omitempty"`
				Cve202427802 *struct{} `json:"CVE-2024-27802,omitempty"`
				Cve202427804 *struct{} `json:"CVE-2024-27804,omitempty"`
				Cve202427805 *struct{} `json:"CVE-2024-27805,omitempty"`
				Cve202427806 *struct{} `json:"CVE-2024-27806,omitempty"`
				Cve202427808 *struct{} `json:"CVE-2024-27808,omitempty"`
				Cve202427809 *struct{} `json:"CVE-2024-27809,omitempty"`
				Cve202427810 *struct{} `json:"CVE-2024-27810,omitempty"`
				Cve202427811 *struct{} `json:"CVE-2024-27811,omitempty"`
				Cve202427813 *struct{} `json:"CVE-2024-27813,omitempty"`
				Cve202427815 *struct{} `json:"CVE-2024-27815,omitempty"`
				Cve202427816 *struct{} `json:"CVE-2024-27816,omitempty"`
				Cve202427817 *struct{} `json:"CVE-2024-27817,omitempty"`
				Cve202427818 *struct{} `json:"CVE-2024-27818,omitempty"`
				Cve202427820 *struct{} `json:"CVE-2024-27820,omitempty"`
				Cve202427821 *struct{} `json:"CVE-2024-27821,omitempty"`
				Cve202427822 *struct{} `json:"CVE-2024-27822,omitempty"`
				Cve202427823 *struct{} `json:"CVE-2024-27823,omitempty"`
				Cve202427824 *struct{} `json:"CVE-2024-27824,omitempty"`
				Cve202427825 *struct{} `json:"CVE-2024-27825,omitempty"`
				Cve202427826 *struct{} `json:"CVE-2024-27826,omitempty"`
				Cve202427827 *struct{} `json:"CVE-2024-27827,omitempty"`
				Cve202427829 *struct{} `json:"CVE-2024-27829,omitempty"`
				Cve202427830 *struct{} `json:"CVE-2024-27830,omitempty"`
				Cve202427831 *struct{} `json:"CVE-2024-27831,omitempty"`
				Cve202427832 *struct{} `json:"CVE-2024-27832,omitempty"`
				Cve202427834 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2024-27834,omitempty"`
				Cve202427836 *struct{} `json:"CVE-2024-27836,omitempty"`
				Cve202427837 *struct{} `json:"CVE-2024-27837,omitempty"`
				Cve202427838 *struct{} `json:"CVE-2024-27838,omitempty"`
				Cve202427840 *struct{} `json:"CVE-2024-27840,omitempty"`
				Cve202427841 *struct{} `json:"CVE-2024-27841,omitempty"`
				Cve202427842 *struct{} `json:"CVE-2024-27842,omitempty"`
				Cve202427843 *struct{} `json:"CVE-2024-27843,omitempty"`
				Cve202427844 *struct{} `json:"CVE-2024-27844,omitempty"`
				Cve202427847 *struct{} `json:"CVE-2024-27847,omitempty"`
				Cve202427848 *struct{} `json:"CVE-2024-27848,omitempty"`
				Cve202427849 *struct{} `json:"CVE-2024-27849,omitempty"`
				Cve202427850 *struct{} `json:"CVE-2024-27850,omitempty"`
				Cve202427851 *struct{} `json:"CVE-2024-27851,omitempty"`
				Cve202427853 *struct{} `json:"CVE-2024-27853,omitempty"`
				Cve202427855 *struct{} `json:"CVE-2024-27855,omitempty"`
				Cve202427856 *struct{} `json:"CVE-2024-27856,omitempty"`
				Cve202427857 *struct{} `json:"CVE-2024-27857,omitempty"`
				Cve202427858 *struct{} `json:"CVE-2024-27858,omitempty"`
				Cve202427859 *struct{} `json:"CVE-2024-27859,omitempty"`
				Cve202427860 *struct{} `json:"CVE-2024-27860,omitempty"`
				Cve202427861 *struct{} `json:"CVE-2024-27861,omitempty"`
				Cve202427862 *struct{} `json:"CVE-2024-27862,omitempty"`
				Cve202427863 *struct{} `json:"CVE-2024-27863,omitempty"`
				Cve202427869 *struct{} `json:"CVE-2024-27869,omitempty"`
				Cve202427871 *struct{} `json:"CVE-2024-27871,omitempty"`
				Cve202427872 *struct{} `json:"CVE-2024-27872,omitempty"`
				Cve202427873 *struct{} `json:"CVE-2024-27873,omitempty"`
				Cve202427875 *struct{} `json:"CVE-2024-27875,omitempty"`
				Cve202427876 *struct{} `json:"CVE-2024-27876,omitempty"`
				Cve202427877 *struct{} `json:"CVE-2024-27877,omitempty"`
				Cve202427878 *struct{} `json:"CVE-2024-27878,omitempty"`
				Cve202427880 *struct{} `json:"CVE-2024-27880,omitempty"`
				Cve202427881 *struct{} `json:"CVE-2024-27881,omitempty"`
				Cve202427882 *struct{} `json:"CVE-2024-27882,omitempty"`
				Cve202427883 *struct{} `json:"CVE-2024-27883,omitempty"`
				Cve202427884 *struct{} `json:"CVE-2024-27884,omitempty"`
				Cve202427885 *struct{} `json:"CVE-2024-27885,omitempty"`
				Cve202427886 *struct{} `json:"CVE-2024-27886,omitempty"`
				Cve202427887 *struct{} `json:"CVE-2024-27887,omitempty"`
				Cve202427888 *struct{} `json:"CVE-2024-27888,omitempty"`
				Cve202438476 *struct{} `json:"CVE-2024-38476,omitempty"`
				Cve202438477 *struct{} `json:"CVE-2024-38477,omitempty"`
				Cve202439573 *struct{} `json:"CVE-2024-39573,omitempty"`
				Cve202439894 *struct{} `json:"CVE-2024-39894,omitempty"`
				Cve202440770 *struct{} `json:"CVE-2024-40770,omitempty"`
				Cve202440771 *struct{} `json:"CVE-2024-40771,omitempty"`
				Cve202440774 *struct{} `json:"CVE-2024-40774,omitempty"`
				Cve202440775 *struct{} `json:"CVE-2024-40775,omitempty"`
				Cve202440776 *struct{} `json:"CVE-2024-40776,omitempty"`
				Cve202440777 *struct{} `json:"CVE-2024-40777,omitempty"`
				Cve202440778 *struct{} `json:"CVE-2024-40778,omitempty"`
				Cve202440779 *struct{} `json:"CVE-2024-40779,omitempty"`
				Cve202440780 *struct{} `json:"CVE-2024-40780,omitempty"`
				Cve202440781 *struct{} `json:"CVE-2024-40781,omitempty"`
				Cve202440782 *struct{} `json:"CVE-2024-40782,omitempty"`
				Cve202440783 *struct{} `json:"CVE-2024-40783,omitempty"`
				Cve202440784 *struct{} `json:"CVE-2024-40784,omitempty"`
				Cve202440785 *struct{} `json:"CVE-2024-40785,omitempty"`
				Cve202440786 *struct{} `json:"CVE-2024-40786,omitempty"`
				Cve202440787 *struct{} `json:"CVE-2024-40787,omitempty"`
				Cve202440788 *struct{} `json:"CVE-2024-40788,omitempty"`
				Cve202440789 *struct{} `json:"CVE-2024-40789,omitempty"`
				Cve202440791 *struct{} `json:"CVE-2024-40791,omitempty"`
				Cve202440792 *struct{} `json:"CVE-2024-40792,omitempty"`
				Cve202440793 *struct{} `json:"CVE-2024-40793,omitempty"`
				Cve202440794 *struct{} `json:"CVE-2024-40794,omitempty"`
				Cve202440795 *struct{} `json:"CVE-2024-40795,omitempty"`
				Cve202440796 *struct{} `json:"CVE-2024-40796,omitempty"`
				Cve202440797 *struct{} `json:"CVE-2024-40797,omitempty"`
				Cve202440798 *struct{} `json:"CVE-2024-40798,omitempty"`
				Cve202440799 *struct{} `json:"CVE-2024-40799,omitempty"`
				Cve202440800 *struct{} `json:"CVE-2024-40800,omitempty"`
				Cve202440801 *struct{} `json:"CVE-2024-40801,omitempty"`
				Cve202440802 *struct{} `json:"CVE-2024-40802,omitempty"`
				Cve202440803 *struct{} `json:"CVE-2024-40803,omitempty"`
				Cve202440804 *struct{} `json:"CVE-2024-40804,omitempty"`
				Cve202440805 *struct{} `json:"CVE-2024-40805,omitempty"`
				Cve202440806 *struct{} `json:"CVE-2024-40806,omitempty"`
				Cve202440807 *struct{} `json:"CVE-2024-40807,omitempty"`
				Cve202440809 *struct{} `json:"CVE-2024-40809,omitempty"`
				Cve202440810 *struct{} `json:"CVE-2024-40810,omitempty"`
				Cve202440811 *struct{} `json:"CVE-2024-40811,omitempty"`
				Cve202440812 *struct{} `json:"CVE-2024-40812,omitempty"`
				Cve202440814 *struct{} `json:"CVE-2024-40814,omitempty"`
				Cve202440815 *struct{} `json:"CVE-2024-40815,omitempty"`
				Cve202440816 *struct{} `json:"CVE-2024-40816,omitempty"`
				Cve202440817 *struct{} `json:"CVE-2024-40817,omitempty"`
				Cve202440818 *struct{} `json:"CVE-2024-40818,omitempty"`
				Cve202440821 *struct{} `json:"CVE-2024-40821,omitempty"`
				Cve202440822 *struct{} `json:"CVE-2024-40822,omitempty"`
				Cve202440823 *struct{} `json:"CVE-2024-40823,omitempty"`
				Cve202440824 *struct{} `json:"CVE-2024-40824,omitempty"`
				Cve202440825 *struct{} `json:"CVE-2024-40825,omitempty"`
				Cve202440826 *struct{} `json:"CVE-2024-40826,omitempty"`
				Cve202440827 *struct{} `json:"CVE-2024-40827,omitempty"`
				Cve202440828 *struct{} `json:"CVE-2024-40828,omitempty"`
				Cve202440829 *struct{} `json:"CVE-2024-40829,omitempty"`
				Cve202440831 *struct{} `json:"CVE-2024-40831,omitempty"`
				Cve202440832 *struct{} `json:"CVE-2024-40832,omitempty"`
				Cve202440833 *struct{} `json:"CVE-2024-40833,omitempty"`
				Cve202440834 *struct{} `json:"CVE-2024-40834,omitempty"`
				Cve202440835 *struct{} `json:"CVE-2024-40835,omitempty"`
				Cve202440836 *struct{} `json:"CVE-2024-40836,omitempty"`
				Cve202440837 *struct{} `json:"CVE-2024-40837,omitempty"`
				Cve202440838 *struct{} `json:"CVE-2024-40838,omitempty"`
				Cve202440841 *struct{} `json:"CVE-2024-40841,omitempty"`
				Cve202440842 *struct{} `json:"CVE-2024-40842,omitempty"`
				Cve202440843 *struct{} `json:"CVE-2024-40843,omitempty"`
				Cve202440844 *struct{} `json:"CVE-2024-40844,omitempty"`
				Cve202440845 *struct{} `json:"CVE-2024-40845,omitempty"`
				Cve202440846 *struct{} `json:"CVE-2024-40846,omitempty"`
				Cve202440847 *struct{} `json:"CVE-2024-40847,omitempty"`
				Cve202440848 *struct{} `json:"CVE-2024-40848,omitempty"`
				Cve202440849 *struct{} `json:"CVE-2024-40849,omitempty"`
				Cve202440850 *struct{} `json:"CVE-2024-40850,omitempty"`
				Cve202440854 *struct{} `json:"CVE-2024-40854,omitempty"`
				Cve202440855 *struct{} `json:"CVE-2024-40855,omitempty"`
				Cve202440856 *struct{} `json:"CVE-2024-40856,omitempty"`
				Cve202440857 *struct{} `json:"CVE-2024-40857,omitempty"`
				Cve202440858 *struct{} `json:"CVE-2024-40858,omitempty"`
				Cve202440859 *struct{} `json:"CVE-2024-40859,omitempty"`
				Cve202440860 *struct{} `json:"CVE-2024-40860,omitempty"`
				Cve202440861 *struct{} `json:"CVE-2024-40861,omitempty"`
				Cve202440864 *struct{} `json:"CVE-2024-40864,omitempty"`
				Cve202440866 *struct{} `json:"CVE-2024-40866,omitempty"`
				Cve202441957 *struct{} `json:"CVE-2024-41957,omitempty"`
				Cve202443398 *struct{} `json:"CVE-2024-43398,omitempty"`
				Cve202444122 *struct{} `json:"CVE-2024-44122,omitempty"`
				Cve202444123 *struct{} `json:"CVE-2024-44123,omitempty"`
				Cve202444125 *struct{} `json:"CVE-2024-44125,omitempty"`
				Cve202444126 *struct{} `json:"CVE-2024-44126,omitempty"`
				Cve202444128 *struct{} `json:"CVE-2024-44128,omitempty"`
				Cve202444129 *struct{} `json:"CVE-2024-44129,omitempty"`
				Cve202444130 *struct{} `json:"CVE-2024-44130,omitempty"`
				Cve202444131 *struct{} `json:"CVE-2024-44131,omitempty"`
				Cve202444132 *struct{} `json:"CVE-2024-44132,omitempty"`
				Cve202444133 *struct{} `json:"CVE-2024-44133,omitempty"`
				Cve202444134 *struct{} `json:"CVE-2024-44134,omitempty"`
				Cve202444135 *struct{} `json:"CVE-2024-44135,omitempty"`
				Cve202444137 *struct{} `json:"CVE-2024-44137,omitempty"`
				Cve202444141 *struct{} `json:"CVE-2024-44141,omitempty"`
				Cve202444144 *struct{} `json:"CVE-2024-44144,omitempty"`
				Cve202444145 *struct{} `json:"CVE-2024-44145,omitempty"`
				Cve202444146 *struct{} `json:"CVE-2024-44146,omitempty"`
				Cve202444148 *struct{} `json:"CVE-2024-44148,omitempty"`
				Cve202444149 *struct{} `json:"CVE-2024-44149,omitempty"`
				Cve202444151 *struct{} `json:"CVE-2024-44151,omitempty"`
				Cve202444152 *struct{} `json:"CVE-2024-44152,omitempty"`
				Cve202444153 *struct{} `json:"CVE-2024-44153,omitempty"`
				Cve202444154 *struct{} `json:"CVE-2024-44154,omitempty"`
				Cve202444155 *struct{} `json:"CVE-2024-44155,omitempty"`
				Cve202444156 *struct{} `json:"CVE-2024-44156,omitempty"`
				Cve202444158 *struct{} `json:"CVE-2024-44158,omitempty"`
				Cve202444159 *struct{} `json:"CVE-2024-44159,omitempty"`
				Cve202444160 *struct{} `json:"CVE-2024-44160,omitempty"`
				Cve202444161 *struct{} `json:"CVE-2024-44161,omitempty"`
				Cve202444163 *struct{} `json:"CVE-2024-44163,omitempty"`
				Cve202444164 *struct{} `json:"CVE-2024-44164,omitempty"`
				Cve202444165 *struct{} `json:"CVE-2024-44165,omitempty"`
				Cve202444166 *struct{} `json:"CVE-2024-44166,omitempty"`
				Cve202444167 *struct{} `json:"CVE-2024-44167,omitempty"`
				Cve202444168 *struct{} `json:"CVE-2024-44168,omitempty"`
				Cve202444169 *struct{} `json:"CVE-2024-44169,omitempty"`
				Cve202444170 *struct{} `json:"CVE-2024-44170,omitempty"`
				Cve202444172 *struct{} `json:"CVE-2024-44172,omitempty"`
				Cve202444174 *struct{} `json:"CVE-2024-44174,omitempty"`
				Cve202444175 *struct{} `json:"CVE-2024-44175,omitempty"`
				Cve202444176 *struct{} `json:"CVE-2024-44176,omitempty"`
				Cve202444177 *struct{} `json:"CVE-2024-44177,omitempty"`
				Cve202444178 *struct{} `json:"CVE-2024-44178,omitempty"`
				Cve202444179 *struct{} `json:"CVE-2024-44179,omitempty"`
				Cve202444181 *struct{} `json:"CVE-2024-44181,omitempty"`
				Cve202444182 *struct{} `json:"CVE-2024-44182,omitempty"`
				Cve202444183 *struct{} `json:"CVE-2024-44183,omitempty"`
				Cve202444184 *struct{} `json:"CVE-2024-44184,omitempty"`
				Cve202444185 *struct{} `json:"CVE-2024-44185,omitempty"`
				Cve202444186 *struct{} `json:"CVE-2024-44186,omitempty"`
				Cve202444187 *struct{} `json:"CVE-2024-44187,omitempty"`
				Cve202444188 *struct{} `json:"CVE-2024-44188,omitempty"`
				Cve202444189 *struct{} `json:"CVE-2024-44189,omitempty"`
				Cve202444190 *struct{} `json:"CVE-2024-44190,omitempty"`
				Cve202444191 *struct{} `json:"CVE-2024-44191,omitempty"`
				Cve202444192 *struct{} `json:"CVE-2024-44192,omitempty"`
				Cve202444194 *struct{} `json:"CVE-2024-44194,omitempty"`
				Cve202444195 *struct{} `json:"CVE-2024-44195,omitempty"`
				Cve202444196 *struct{} `json:"CVE-2024-44196,omitempty"`
				Cve202444197 *struct{} `json:"CVE-2024-44197,omitempty"`
				Cve202444198 *struct{} `json:"CVE-2024-44198,omitempty"`
				Cve202444199 *struct{} `json:"CVE-2024-44199,omitempty"`
				Cve202444200 *struct{} `json:"CVE-2024-44200,omitempty"`
				Cve202444201 *struct{} `json:"CVE-2024-44201,omitempty"`
				Cve202444203 *struct{} `json:"CVE-2024-44203,omitempty"`
				Cve202444205 *struct{} `json:"CVE-2024-44205,omitempty"`
				Cve202444206 *struct{} `json:"CVE-2024-44206,omitempty"`
				Cve202444208 *struct{} `json:"CVE-2024-44208,omitempty"`
				Cve202444210 *struct{} `json:"CVE-2024-44210,omitempty"`
				Cve202444211 *struct{} `json:"CVE-2024-44211,omitempty"`
				Cve202444212 *struct{} `json:"CVE-2024-44212,omitempty"`
				Cve202444213 *struct{} `json:"CVE-2024-44213,omitempty"`
				Cve202444215 *struct{} `json:"CVE-2024-44215,omitempty"`
				Cve202444216 *struct{} `json:"CVE-2024-44216,omitempty"`
				Cve202444218 *struct{} `json:"CVE-2024-44218,omitempty"`
				Cve202444219 *struct{} `json:"CVE-2024-44219,omitempty"`
				Cve202444220 *struct{} `json:"CVE-2024-44220,omitempty"`
				Cve202444222 *struct{} `json:"CVE-2024-44222,omitempty"`
				Cve202444223 *struct{} `json:"CVE-2024-44223,omitempty"`
				Cve202444224 *struct{} `json:"CVE-2024-44224,omitempty"`
				Cve202444225 *struct{} `json:"CVE-2024-44225,omitempty"`
				Cve202444227 *struct{} `json:"CVE-2024-44227,omitempty"`
				Cve202444229 *struct{} `json:"CVE-2024-44229,omitempty"`
				Cve202444231 *struct{} `json:"CVE-2024-44231,omitempty"`
				Cve202444232 *struct{} `json:"CVE-2024-44232,omitempty"`
				Cve202444233 *struct{} `json:"CVE-2024-44233,omitempty"`
				Cve202444234 *struct{} `json:"CVE-2024-44234,omitempty"`
				Cve202444236 *struct{} `json:"CVE-2024-44236,omitempty"`
				Cve202444237 *struct{} `json:"CVE-2024-44237,omitempty"`
				Cve202444238 *struct{} `json:"CVE-2024-44238,omitempty"`
				Cve202444239 *struct{} `json:"CVE-2024-44239,omitempty"`
				Cve202444240 *struct{} `json:"CVE-2024-44240,omitempty"`
				Cve202444241 *struct{} `json:"CVE-2024-44241,omitempty"`
				Cve202444242 *struct{} `json:"CVE-2024-44242,omitempty"`
				Cve202444243 *struct{} `json:"CVE-2024-44243,omitempty"`
				Cve202444244 *struct{} `json:"CVE-2024-44244,omitempty"`
				Cve202444245 *struct{} `json:"CVE-2024-44245,omitempty"`
				Cve202444246 *struct{} `json:"CVE-2024-44246,omitempty"`
				Cve202444247 *struct{} `json:"CVE-2024-44247,omitempty"`
				Cve202444248 *struct{} `json:"CVE-2024-44248,omitempty"`
				Cve202444250 *struct{} `json:"CVE-2024-44250,omitempty"`
				Cve202444253 *struct{} `json:"CVE-2024-44253,omitempty"`
				Cve202444254 *struct{} `json:"CVE-2024-44254,omitempty"`
				Cve202444255 *struct{} `json:"CVE-2024-44255,omitempty"`
				Cve202444256 *struct{} `json:"CVE-2024-44256,omitempty"`
				Cve202444257 *struct{} `json:"CVE-2024-44257,omitempty"`
				Cve202444259 *struct{} `json:"CVE-2024-44259,omitempty"`
				Cve202444260 *struct{} `json:"CVE-2024-44260,omitempty"`
				Cve202444264 *struct{} `json:"CVE-2024-44264,omitempty"`
				Cve202444265 *struct{} `json:"CVE-2024-44265,omitempty"`
				Cve202444267 *struct{} `json:"CVE-2024-44267,omitempty"`
				Cve202444269 *struct{} `json:"CVE-2024-44269,omitempty"`
				Cve202444270 *struct{} `json:"CVE-2024-44270,omitempty"`
				Cve202444271 *struct{} `json:"CVE-2024-44271,omitempty"`
				Cve202444273 *struct{} `json:"CVE-2024-44273,omitempty"`
				Cve202444275 *struct{} `json:"CVE-2024-44275,omitempty"`
				Cve202444277 *struct{} `json:"CVE-2024-44277,omitempty"`
				Cve202444278 *struct{} `json:"CVE-2024-44278,omitempty"`
				Cve202444279 *struct{} `json:"CVE-2024-44279,omitempty"`
				Cve202444280 *struct{} `json:"CVE-2024-44280,omitempty"`
				Cve202444281 *struct{} `json:"CVE-2024-44281,omitempty"`
				Cve202444282 *struct{} `json:"CVE-2024-44282,omitempty"`
				Cve202444283 *struct{} `json:"CVE-2024-44283,omitempty"`
				Cve202444284 *struct{} `json:"CVE-2024-44284,omitempty"`
				Cve202444285 *struct{} `json:"CVE-2024-44285,omitempty"`
				Cve202444286 *struct{} `json:"CVE-2024-44286,omitempty"`
				Cve202444287 *struct{} `json:"CVE-2024-44287,omitempty"`
				Cve202444289 *struct{} `json:"CVE-2024-44289,omitempty"`
				Cve202444290 *struct{} `json:"CVE-2024-44290,omitempty"`
				Cve202444291 *struct{} `json:"CVE-2024-44291,omitempty"`
				Cve202444292 *struct{} `json:"CVE-2024-44292,omitempty"`
				Cve202444293 *struct{} `json:"CVE-2024-44293,omitempty"`
				Cve202444294 *struct{} `json:"CVE-2024-44294,omitempty"`
				Cve202444295 *struct{} `json:"CVE-2024-44295,omitempty"`
				Cve202444296 *struct{} `json:"CVE-2024-44296,omitempty"`
				Cve202444297 *struct{} `json:"CVE-2024-44297,omitempty"`
				Cve202444298 *struct{} `json:"CVE-2024-44298,omitempty"`
				Cve202444299 *struct{} `json:"CVE-2024-44299,omitempty"`
				Cve202444300 *struct{} `json:"CVE-2024-44300,omitempty"`
				Cve202444301 *struct{} `json:"CVE-2024-44301,omitempty"`
				Cve202444302 *struct{} `json:"CVE-2024-44302,omitempty"`
				Cve202444303 *struct{} `json:"CVE-2024-44303,omitempty"`
				Cve202444305 *struct{} `json:"CVE-2024-44305,omitempty"`
				Cve202444306 *struct{} `json:"CVE-2024-44306,omitempty"`
				Cve202444307 *struct{} `json:"CVE-2024-44307,omitempty"`
				Cve202444308 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2024-44308,omitempty"`
				Cve202444309 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2024-44309,omitempty"`
				Cve202445306 *struct{} `json:"CVE-2024-45306,omitempty"`
				Cve202445490 *struct{} `json:"CVE-2024-45490,omitempty"`
				Cve20244558  *struct{} `json:"CVE-2024-4558,omitempty"`
				Cve202448958 *struct{} `json:"CVE-2024-48958,omitempty"`
				Cve202449761 *struct{} `json:"CVE-2024-49761,omitempty"`
				Cve202454463 *struct{} `json:"CVE-2024-54463,omitempty"`
				Cve202454465 *struct{} `json:"CVE-2024-54465,omitempty"`
				Cve202454466 *struct{} `json:"CVE-2024-54466,omitempty"`
				Cve202454467 *struct{} `json:"CVE-2024-54467,omitempty"`
				Cve202454468 *struct{} `json:"CVE-2024-54468,omitempty"`
				Cve202454469 *struct{} `json:"CVE-2024-54469,omitempty"`
				Cve202454471 *struct{} `json:"CVE-2024-54471,omitempty"`
				Cve202454473 *struct{} `json:"CVE-2024-54473,omitempty"`
				Cve202454474 *struct{} `json:"CVE-2024-54474,omitempty"`
				Cve202454475 *struct{} `json:"CVE-2024-54475,omitempty"`
				Cve202454476 *struct{} `json:"CVE-2024-54476,omitempty"`
				Cve202454477 *struct{} `json:"CVE-2024-54477,omitempty"`
				Cve202454478 *struct{} `json:"CVE-2024-54478,omitempty"`
				Cve202454479 *struct{} `json:"CVE-2024-54479,omitempty"`
				Cve202454484 *struct{} `json:"CVE-2024-54484,omitempty"`
				Cve202454485 *struct{} `json:"CVE-2024-54485,omitempty"`
				Cve202454486 *struct{} `json:"CVE-2024-54486,omitempty"`
				Cve202454488 *struct{} `json:"CVE-2024-54488,omitempty"`
				Cve202454489 *struct{} `json:"CVE-2024-54489,omitempty"`
				Cve202454490 *struct{} `json:"CVE-2024-54490,omitempty"`
				Cve202454491 *struct{} `json:"CVE-2024-54491,omitempty"`
				Cve202454492 *struct{} `json:"CVE-2024-54492,omitempty"`
				Cve202454493 *struct{} `json:"CVE-2024-54493,omitempty"`
				Cve202454494 *struct{} `json:"CVE-2024-54494,omitempty"`
				Cve202454495 *struct{} `json:"CVE-2024-54495,omitempty"`
				Cve202454497 *struct{} `json:"CVE-2024-54497,omitempty"`
				Cve202454498 *struct{} `json:"CVE-2024-54498,omitempty"`
				Cve202454499 *struct{} `json:"CVE-2024-54499,omitempty"`
				Cve202454500 *struct{} `json:"CVE-2024-54500,omitempty"`
				Cve202454501 *struct{} `json:"CVE-2024-54501,omitempty"`
				Cve202454502 *struct{} `json:"CVE-2024-54502,omitempty"`
				Cve202454504 *struct{} `json:"CVE-2024-54504,omitempty"`
				Cve202454505 *struct{} `json:"CVE-2024-54505,omitempty"`
				Cve202454506 *struct{} `json:"CVE-2024-54506,omitempty"`
				Cve202454507 *struct{} `json:"CVE-2024-54507,omitempty"`
				Cve202454508 *struct{} `json:"CVE-2024-54508,omitempty"`
				Cve202454509 *struct{} `json:"CVE-2024-54509,omitempty"`
				Cve202454510 *struct{} `json:"CVE-2024-54510,omitempty"`
				Cve202454513 *struct{} `json:"CVE-2024-54513,omitempty"`
				Cve202454514 *struct{} `json:"CVE-2024-54514,omitempty"`
				Cve202454515 *struct{} `json:"CVE-2024-54515,omitempty"`
				Cve202454516 *struct{} `json:"CVE-2024-54516,omitempty"`
				Cve202454517 *struct{} `json:"CVE-2024-54517,omitempty"`
				Cve202454518 *struct{} `json:"CVE-2024-54518,omitempty"`
				Cve202454519 *struct{} `json:"CVE-2024-54519,omitempty"`
				Cve202454520 *struct{} `json:"CVE-2024-54520,omitempty"`
				Cve202454522 *struct{} `json:"CVE-2024-54522,omitempty"`
				Cve202454523 *struct{} `json:"CVE-2024-54523,omitempty"`
				Cve202454524 *struct{} `json:"CVE-2024-54524,omitempty"`
				Cve202454525 *struct{} `json:"CVE-2024-54525,omitempty"`
				Cve202454526 *struct{} `json:"CVE-2024-54526,omitempty"`
				Cve202454527 *struct{} `json:"CVE-2024-54527,omitempty"`
				Cve202454528 *struct{} `json:"CVE-2024-54528,omitempty"`
				Cve202454529 *struct{} `json:"CVE-2024-54529,omitempty"`
				Cve202454530 *struct{} `json:"CVE-2024-54530,omitempty"`
				Cve202454531 *struct{} `json:"CVE-2024-54531,omitempty"`
				Cve202454533 *struct{} `json:"CVE-2024-54533,omitempty"`
				Cve202454534 *struct{} `json:"CVE-2024-54534,omitempty"`
				Cve202454535 *struct{} `json:"CVE-2024-54535,omitempty"`
				Cve202454536 *struct{} `json:"CVE-2024-54536,omitempty"`
				Cve202454537 *struct{} `json:"CVE-2024-54537,omitempty"`
				Cve202454538 *struct{} `json:"CVE-2024-54538,omitempty"`
				Cve202454539 *struct{} `json:"CVE-2024-54539,omitempty"`
				Cve202454541 *struct{} `json:"CVE-2024-54541,omitempty"`
				Cve202454542 *struct{} `json:"CVE-2024-54542,omitempty"`
				Cve202454543 *struct{} `json:"CVE-2024-54543,omitempty"`
				Cve202454546 *struct{} `json:"CVE-2024-54546,omitempty"`
				Cve202454547 *struct{} `json:"CVE-2024-54547,omitempty"`
				Cve202454549 *struct{} `json:"CVE-2024-54549,omitempty"`
				Cve202454550 *struct{} `json:"CVE-2024-54550,omitempty"`
				Cve202454551 *struct{} `json:"CVE-2024-54551,omitempty"`
				Cve202454554 *struct{} `json:"CVE-2024-54554,omitempty"`
				Cve202454557 *struct{} `json:"CVE-2024-54557,omitempty"`
				Cve202454558 *struct{} `json:"CVE-2024-54558,omitempty"`
				Cve202454559 *struct{} `json:"CVE-2024-54559,omitempty"`
				Cve202454560 *struct{} `json:"CVE-2024-54560,omitempty"`
				Cve202454564 *struct{} `json:"CVE-2024-54564,omitempty"`
				Cve202454565 *struct{} `json:"CVE-2024-54565,omitempty"`
				Cve202454568 *struct{} `json:"CVE-2024-54568,omitempty"`
				Cve202454658 *struct{} `json:"CVE-2024-54658,omitempty"`
				Cve202455549 *struct{} `json:"CVE-2024-55549,omitempty"`
				Cve202456171 *struct{} `json:"CVE-2024-56171,omitempty"`
				Cve20246387  *struct{} `json:"CVE-2024-6387,omitempty"`
				Cve20247264  *struct{} `json:"CVE-2024-7264,omitempty"`
				Cve20248176  *struct{} `json:"CVE-2024-8176,omitempty"`
				Cve20248906  *struct{} `json:"CVE-2024-8906,omitempty"`
				Cve20249681  *struct{} `json:"CVE-2024-9681,omitempty"`
				Cve202514017 *struct{} `json:"CVE-2025-14017,omitempty"`
				Cve202514174 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2025-14174,omitempty"`
				Cve202514524 *struct{} `json:"CVE-2025-14524,omitempty"`
				Cve202514819 *struct{} `json:"CVE-2025-14819,omitempty"`
				Cve202524085 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2025-24085,omitempty"`
				Cve202524086 *struct{} `json:"CVE-2025-24086,omitempty"`
				Cve202524087 *struct{} `json:"CVE-2025-24087,omitempty"`
				Cve202524088 *struct{} `json:"CVE-2025-24088,omitempty"`
				Cve202524092 *struct{} `json:"CVE-2025-24092,omitempty"`
				Cve202524093 *struct{} `json:"CVE-2025-24093,omitempty"`
				Cve202524094 *struct{} `json:"CVE-2025-24094,omitempty"`
				Cve202524096 *struct{} `json:"CVE-2025-24096,omitempty"`
				Cve202524097 *struct{} `json:"CVE-2025-24097,omitempty"`
				Cve202524099 *struct{} `json:"CVE-2025-24099,omitempty"`
				Cve202524100 *struct{} `json:"CVE-2025-24100,omitempty"`
				Cve202524101 *struct{} `json:"CVE-2025-24101,omitempty"`
				Cve202524102 *struct{} `json:"CVE-2025-24102,omitempty"`
				Cve202524103 *struct{} `json:"CVE-2025-24103,omitempty"`
				Cve202524106 *struct{} `json:"CVE-2025-24106,omitempty"`
				Cve202524107 *struct{} `json:"CVE-2025-24107,omitempty"`
				Cve202524108 *struct{} `json:"CVE-2025-24108,omitempty"`
				Cve202524109 *struct{} `json:"CVE-2025-24109,omitempty"`
				Cve202524111 *struct{} `json:"CVE-2025-24111,omitempty"`
				Cve202524112 *struct{} `json:"CVE-2025-24112,omitempty"`
				Cve202524113 *struct{} `json:"CVE-2025-24113,omitempty"`
				Cve202524114 *struct{} `json:"CVE-2025-24114,omitempty"`
				Cve202524115 *struct{} `json:"CVE-2025-24115,omitempty"`
				Cve202524116 *struct{} `json:"CVE-2025-24116,omitempty"`
				Cve202524117 *struct{} `json:"CVE-2025-24117,omitempty"`
				Cve202524118 *struct{} `json:"CVE-2025-24118,omitempty"`
				Cve202524119 *struct{} `json:"CVE-2025-24119,omitempty"`
				Cve202524120 *struct{} `json:"CVE-2025-24120,omitempty"`
				Cve202524121 *struct{} `json:"CVE-2025-24121,omitempty"`
				Cve202524122 *struct{} `json:"CVE-2025-24122,omitempty"`
				Cve202524123 *struct{} `json:"CVE-2025-24123,omitempty"`
				Cve202524124 *struct{} `json:"CVE-2025-24124,omitempty"`
				Cve202524126 *struct{} `json:"CVE-2025-24126,omitempty"`
				Cve202524127 *struct{} `json:"CVE-2025-24127,omitempty"`
				Cve202524128 *struct{} `json:"CVE-2025-24128,omitempty"`
				Cve202524129 *struct{} `json:"CVE-2025-24129,omitempty"`
				Cve202524130 *struct{} `json:"CVE-2025-24130,omitempty"`
				Cve202524131 *struct{} `json:"CVE-2025-24131,omitempty"`
				Cve202524134 *struct{} `json:"CVE-2025-24134,omitempty"`
				Cve202524135 *struct{} `json:"CVE-2025-24135,omitempty"`
				Cve202524136 *struct{} `json:"CVE-2025-24136,omitempty"`
				Cve202524137 *struct{} `json:"CVE-2025-24137,omitempty"`
				Cve202524138 *struct{} `json:"CVE-2025-24138,omitempty"`
				Cve202524139 *struct{} `json:"CVE-2025-24139,omitempty"`
				Cve202524140 *struct{} `json:"CVE-2025-24140,omitempty"`
				Cve202524142 *struct{} `json:"CVE-2025-24142,omitempty"`
				Cve202524143 *struct{} `json:"CVE-2025-24143,omitempty"`
				Cve202524144 *struct{} `json:"CVE-2025-24144,omitempty"`
				Cve202524145 *struct{} `json:"CVE-2025-24145,omitempty"`
				Cve202524146 *struct{} `json:"CVE-2025-24146,omitempty"`
				Cve202524148 *struct{} `json:"CVE-2025-24148,omitempty"`
				Cve202524149 *struct{} `json:"CVE-2025-24149,omitempty"`
				Cve202524150 *struct{} `json:"CVE-2025-24150,omitempty"`
				Cve202524151 *struct{} `json:"CVE-2025-24151,omitempty"`
				Cve202524152 *struct{} `json:"CVE-2025-24152,omitempty"`
				Cve202524153 *struct{} `json:"CVE-2025-24153,omitempty"`
				Cve202524154 *struct{} `json:"CVE-2025-24154,omitempty"`
				Cve202524155 *struct{} `json:"CVE-2025-24155,omitempty"`
				Cve202524156 *struct{} `json:"CVE-2025-24156,omitempty"`
				Cve202524157 *struct{} `json:"CVE-2025-24157,omitempty"`
				Cve202524158 *struct{} `json:"CVE-2025-24158,omitempty"`
				Cve202524159 *struct{} `json:"CVE-2025-24159,omitempty"`
				Cve202524160 *struct{} `json:"CVE-2025-24160,omitempty"`
				Cve202524161 *struct{} `json:"CVE-2025-24161,omitempty"`
				Cve202524162 *struct{} `json:"CVE-2025-24162,omitempty"`
				Cve202524163 *struct{} `json:"CVE-2025-24163,omitempty"`
				Cve202524164 *struct{} `json:"CVE-2025-24164,omitempty"`
				Cve202524165 *struct{} `json:"CVE-2025-24165,omitempty"`
				Cve202524167 *struct{} `json:"CVE-2025-24167,omitempty"`
				Cve202524169 *struct{} `json:"CVE-2025-24169,omitempty"`
				Cve202524170 *struct{} `json:"CVE-2025-24170,omitempty"`
				Cve202524172 *struct{} `json:"CVE-2025-24172,omitempty"`
				Cve202524173 *struct{} `json:"CVE-2025-24173,omitempty"`
				Cve202524174 *struct{} `json:"CVE-2025-24174,omitempty"`
				Cve202524176 *struct{} `json:"CVE-2025-24176,omitempty"`
				Cve202524177 *struct{} `json:"CVE-2025-24177,omitempty"`
				Cve202524178 *struct{} `json:"CVE-2025-24178,omitempty"`
				Cve202524179 *struct{} `json:"CVE-2025-24179,omitempty"`
				Cve202524180 *struct{} `json:"CVE-2025-24180,omitempty"`
				Cve202524181 *struct{} `json:"CVE-2025-24181,omitempty"`
				Cve202524182 *struct{} `json:"CVE-2025-24182,omitempty"`
				Cve202524183 *struct{} `json:"CVE-2025-24183,omitempty"`
				Cve202524184 *struct{} `json:"CVE-2025-24184,omitempty"`
				Cve202524185 *struct{} `json:"CVE-2025-24185,omitempty"`
				Cve202524188 *struct{} `json:"CVE-2025-24188,omitempty"`
				Cve202524189 *struct{} `json:"CVE-2025-24189,omitempty"`
				Cve202524190 *struct{} `json:"CVE-2025-24190,omitempty"`
				Cve202524191 *struct{} `json:"CVE-2025-24191,omitempty"`
				Cve202524192 *struct{} `json:"CVE-2025-24192,omitempty"`
				Cve202524194 *struct{} `json:"CVE-2025-24194,omitempty"`
				Cve202524195 *struct{} `json:"CVE-2025-24195,omitempty"`
				Cve202524196 *struct{} `json:"CVE-2025-24196,omitempty"`
				Cve202524197 *struct{} `json:"CVE-2025-24197,omitempty"`
				Cve202524198 *struct{} `json:"CVE-2025-24198,omitempty"`
				Cve202524199 *struct{} `json:"CVE-2025-24199,omitempty"`
				Cve202524201 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2025-24201,omitempty"`
				Cve202524202 *struct{} `json:"CVE-2025-24202,omitempty"`
				Cve202524203 *struct{} `json:"CVE-2025-24203,omitempty"`
				Cve202524204 *struct{} `json:"CVE-2025-24204,omitempty"`
				Cve202524205 *struct{} `json:"CVE-2025-24205,omitempty"`
				Cve202524206 *struct{} `json:"CVE-2025-24206,omitempty"`
				Cve202524207 *struct{} `json:"CVE-2025-24207,omitempty"`
				Cve202524209 *struct{} `json:"CVE-2025-24209,omitempty"`
				Cve202524210 *struct{} `json:"CVE-2025-24210,omitempty"`
				Cve202524211 *struct{} `json:"CVE-2025-24211,omitempty"`
				Cve202524212 *struct{} `json:"CVE-2025-24212,omitempty"`
				Cve202524213 *struct{} `json:"CVE-2025-24213,omitempty"`
				Cve202524214 *struct{} `json:"CVE-2025-24214,omitempty"`
				Cve202524215 *struct{} `json:"CVE-2025-24215,omitempty"`
				Cve202524216 *struct{} `json:"CVE-2025-24216,omitempty"`
				Cve202524217 *struct{} `json:"CVE-2025-24217,omitempty"`
				Cve202524218 *struct{} `json:"CVE-2025-24218,omitempty"`
				Cve202524222 *struct{} `json:"CVE-2025-24222,omitempty"`
				Cve202524223 *struct{} `json:"CVE-2025-24223,omitempty"`
				Cve202524224 *struct{} `json:"CVE-2025-24224,omitempty"`
				Cve202524228 *struct{} `json:"CVE-2025-24228,omitempty"`
				Cve202524229 *struct{} `json:"CVE-2025-24229,omitempty"`
				Cve202524230 *struct{} `json:"CVE-2025-24230,omitempty"`
				Cve202524231 *struct{} `json:"CVE-2025-24231,omitempty"`
				Cve202524232 *struct{} `json:"CVE-2025-24232,omitempty"`
				Cve202524233 *struct{} `json:"CVE-2025-24233,omitempty"`
				Cve202524234 *struct{} `json:"CVE-2025-24234,omitempty"`
				Cve202524235 *struct{} `json:"CVE-2025-24235,omitempty"`
				Cve202524236 *struct{} `json:"CVE-2025-24236,omitempty"`
				Cve202524237 *struct{} `json:"CVE-2025-24237,omitempty"`
				Cve202524238 *struct{} `json:"CVE-2025-24238,omitempty"`
				Cve202524239 *struct{} `json:"CVE-2025-24239,omitempty"`
				Cve202524240 *struct{} `json:"CVE-2025-24240,omitempty"`
				Cve202524241 *struct{} `json:"CVE-2025-24241,omitempty"`
				Cve202524242 *struct{} `json:"CVE-2025-24242,omitempty"`
				Cve202524243 *struct{} `json:"CVE-2025-24243,omitempty"`
				Cve202524244 *struct{} `json:"CVE-2025-24244,omitempty"`
				Cve202524245 *struct{} `json:"CVE-2025-24245,omitempty"`
				Cve202524246 *struct{} `json:"CVE-2025-24246,omitempty"`
				Cve202524247 *struct{} `json:"CVE-2025-24247,omitempty"`
				Cve202524248 *struct{} `json:"CVE-2025-24248,omitempty"`
				Cve202524249 *struct{} `json:"CVE-2025-24249,omitempty"`
				Cve202524250 *struct{} `json:"CVE-2025-24250,omitempty"`
				Cve202524251 *struct{} `json:"CVE-2025-24251,omitempty"`
				Cve202524252 *struct{} `json:"CVE-2025-24252,omitempty"`
				Cve202524253 *struct{} `json:"CVE-2025-24253,omitempty"`
				Cve202524254 *struct{} `json:"CVE-2025-24254,omitempty"`
				Cve202524255 *struct{} `json:"CVE-2025-24255,omitempty"`
				Cve202524256 *struct{} `json:"CVE-2025-24256,omitempty"`
				Cve202524257 *struct{} `json:"CVE-2025-24257,omitempty"`
				Cve202524258 *struct{} `json:"CVE-2025-24258,omitempty"`
				Cve202524259 *struct{} `json:"CVE-2025-24259,omitempty"`
				Cve202524260 *struct{} `json:"CVE-2025-24260,omitempty"`
				Cve202524261 *struct{} `json:"CVE-2025-24261,omitempty"`
				Cve202524262 *struct{} `json:"CVE-2025-24262,omitempty"`
				Cve202524263 *struct{} `json:"CVE-2025-24263,omitempty"`
				Cve202524264 *struct{} `json:"CVE-2025-24264,omitempty"`
				Cve202524265 *struct{} `json:"CVE-2025-24265,omitempty"`
				Cve202524266 *struct{} `json:"CVE-2025-24266,omitempty"`
				Cve202524267 *struct{} `json:"CVE-2025-24267,omitempty"`
				Cve202524268 *struct{} `json:"CVE-2025-24268,omitempty"`
				Cve202524269 *struct{} `json:"CVE-2025-24269,omitempty"`
				Cve202524270 *struct{} `json:"CVE-2025-24270,omitempty"`
				Cve202524271 *struct{} `json:"CVE-2025-24271,omitempty"`
				Cve202524272 *struct{} `json:"CVE-2025-24272,omitempty"`
				Cve202524273 *struct{} `json:"CVE-2025-24273,omitempty"`
				Cve202524274 *struct{} `json:"CVE-2025-24274,omitempty"`
				Cve202524276 *struct{} `json:"CVE-2025-24276,omitempty"`
				Cve202524277 *struct{} `json:"CVE-2025-24277,omitempty"`
				Cve202524278 *struct{} `json:"CVE-2025-24278,omitempty"`
				Cve202524279 *struct{} `json:"CVE-2025-24279,omitempty"`
				Cve202524280 *struct{} `json:"CVE-2025-24280,omitempty"`
				Cve202524281 *struct{} `json:"CVE-2025-24281,omitempty"`
				Cve202524282 *struct{} `json:"CVE-2025-24282,omitempty"`
				Cve202524283 *struct{} `json:"CVE-2025-24283,omitempty"`
				Cve202524284 *struct{} `json:"CVE-2025-24284,omitempty"`
				Cve202524855 *struct{} `json:"CVE-2025-24855,omitempty"`
				Cve202526465 *struct{} `json:"CVE-2025-26465,omitempty"`
				Cve202526466 *struct{} `json:"CVE-2025-26466,omitempty"`
				Cve202527113 *struct{} `json:"CVE-2025-27113,omitempty"`
				Cve202530424 *struct{} `json:"CVE-2025-30424,omitempty"`
				Cve202530425 *struct{} `json:"CVE-2025-30425,omitempty"`
				Cve202530426 *struct{} `json:"CVE-2025-30426,omitempty"`
				Cve202530427 *struct{} `json:"CVE-2025-30427,omitempty"`
				Cve202530429 *struct{} `json:"CVE-2025-30429,omitempty"`
				Cve202530430 *struct{} `json:"CVE-2025-30430,omitempty"`
				Cve202530431 *struct{} `json:"CVE-2025-30431,omitempty"`
				Cve202530432 *struct{} `json:"CVE-2025-30432,omitempty"`
				Cve202530433 *struct{} `json:"CVE-2025-30433,omitempty"`
				Cve202530435 *struct{} `json:"CVE-2025-30435,omitempty"`
				Cve202530437 *struct{} `json:"CVE-2025-30437,omitempty"`
				Cve202530438 *struct{} `json:"CVE-2025-30438,omitempty"`
				Cve202530439 *struct{} `json:"CVE-2025-30439,omitempty"`
				Cve202530440 *struct{} `json:"CVE-2025-30440,omitempty"`
				Cve202530442 *struct{} `json:"CVE-2025-30442,omitempty"`
				Cve202530443 *struct{} `json:"CVE-2025-30443,omitempty"`
				Cve202530444 *struct{} `json:"CVE-2025-30444,omitempty"`
				Cve202530445 *struct{} `json:"CVE-2025-30445,omitempty"`
				Cve202530446 *struct{} `json:"CVE-2025-30446,omitempty"`
				Cve202530447 *struct{} `json:"CVE-2025-30447,omitempty"`
				Cve202530448 *struct{} `json:"CVE-2025-30448,omitempty"`
				Cve202530449 *struct{} `json:"CVE-2025-30449,omitempty"`
				Cve202530450 *struct{} `json:"CVE-2025-30450,omitempty"`
				Cve202530451 *struct{} `json:"CVE-2025-30451,omitempty"`
				Cve202530452 *struct{} `json:"CVE-2025-30452,omitempty"`
				Cve202530453 *struct{} `json:"CVE-2025-30453,omitempty"`
				Cve202530454 *struct{} `json:"CVE-2025-30454,omitempty"`
				Cve202530455 *struct{} `json:"CVE-2025-30455,omitempty"`
				Cve202530456 *struct{} `json:"CVE-2025-30456,omitempty"`
				Cve202530457 *struct{} `json:"CVE-2025-30457,omitempty"`
				Cve202530458 *struct{} `json:"CVE-2025-30458,omitempty"`
				Cve202530459 *struct{} `json:"CVE-2025-30459,omitempty"`
				Cve202530460 *struct{} `json:"CVE-2025-30460,omitempty"`
				Cve202530461 *struct{} `json:"CVE-2025-30461,omitempty"`
				Cve202530462 *struct{} `json:"CVE-2025-30462,omitempty"`
				Cve202530463 *struct{} `json:"CVE-2025-30463,omitempty"`
				Cve202530464 *struct{} `json:"CVE-2025-30464,omitempty"`
				Cve202530465 *struct{} `json:"CVE-2025-30465,omitempty"`
				Cve202530466 *struct{} `json:"CVE-2025-30466,omitempty"`
				Cve202530467 *struct{} `json:"CVE-2025-30467,omitempty"`
				Cve202530470 *struct{} `json:"CVE-2025-30470,omitempty"`
				Cve202530471 *struct{} `json:"CVE-2025-30471,omitempty"`
				Cve202531182 *struct{} `json:"CVE-2025-31182,omitempty"`
				Cve202531183 *struct{} `json:"CVE-2025-31183,omitempty"`
				Cve202531184 *struct{} `json:"CVE-2025-31184,omitempty"`
				Cve202531187 *struct{} `json:"CVE-2025-31187,omitempty"`
				Cve202531188 *struct{} `json:"CVE-2025-31188,omitempty"`
				Cve202531189 *struct{} `json:"CVE-2025-31189,omitempty"`
				Cve202531191 *struct{} `json:"CVE-2025-31191,omitempty"`
				Cve202531192 *struct{} `json:"CVE-2025-31192,omitempty"`
				Cve202531194 *struct{} `json:"CVE-2025-31194,omitempty"`
				Cve202531195 *struct{} `json:"CVE-2025-31195,omitempty"`
				Cve202531196 *struct{} `json:"CVE-2025-31196,omitempty"`
				Cve202531197 *struct{} `json:"CVE-2025-31197,omitempty"`
				Cve202531198 *struct{} `json:"CVE-2025-31198,omitempty"`
				Cve202531199 *struct{} `json:"CVE-2025-31199,omitempty"`
				Cve202531200 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2025-31200,omitempty"`
				Cve202531201 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2025-31201,omitempty"`
				Cve202531202 *struct{} `json:"CVE-2025-31202,omitempty"`
				Cve202531203 *struct{} `json:"CVE-2025-31203,omitempty"`
				Cve202531204 *struct{} `json:"CVE-2025-31204,omitempty"`
				Cve202531205 *struct{} `json:"CVE-2025-31205,omitempty"`
				Cve202531206 *struct{} `json:"CVE-2025-31206,omitempty"`
				Cve202531208 *struct{} `json:"CVE-2025-31208,omitempty"`
				Cve202531209 *struct{} `json:"CVE-2025-31209,omitempty"`
				Cve202531212 *struct{} `json:"CVE-2025-31212,omitempty"`
				Cve202531213 *struct{} `json:"CVE-2025-31213,omitempty"`
				Cve202531215 *struct{} `json:"CVE-2025-31215,omitempty"`
				Cve202531217 *struct{} `json:"CVE-2025-31217,omitempty"`
				Cve202531218 *struct{} `json:"CVE-2025-31218,omitempty"`
				Cve202531219 *struct{} `json:"CVE-2025-31219,omitempty"`
				Cve202531220 *struct{} `json:"CVE-2025-31220,omitempty"`
				Cve202531221 *struct{} `json:"CVE-2025-31221,omitempty"`
				Cve202531222 *struct{} `json:"CVE-2025-31222,omitempty"`
				Cve202531223 *struct{} `json:"CVE-2025-31223,omitempty"`
				Cve202531224 *struct{} `json:"CVE-2025-31224,omitempty"`
				Cve202531226 *struct{} `json:"CVE-2025-31226,omitempty"`
				Cve202531231 *struct{} `json:"CVE-2025-31231,omitempty"`
				Cve202531232 *struct{} `json:"CVE-2025-31232,omitempty"`
				Cve202531233 *struct{} `json:"CVE-2025-31233,omitempty"`
				Cve202531234 *struct{} `json:"CVE-2025-31234,omitempty"`
				Cve202531235 *struct{} `json:"CVE-2025-31235,omitempty"`
				Cve202531236 *struct{} `json:"CVE-2025-31236,omitempty"`
				Cve202531237 *struct{} `json:"CVE-2025-31237,omitempty"`
				Cve202531238 *struct{} `json:"CVE-2025-31238,omitempty"`
				Cve202531239 *struct{} `json:"CVE-2025-31239,omitempty"`
				Cve202531240 *struct{} `json:"CVE-2025-31240,omitempty"`
				Cve202531241 *struct{} `json:"CVE-2025-31241,omitempty"`
				Cve202531242 *struct{} `json:"CVE-2025-31242,omitempty"`
				Cve202531243 *struct{} `json:"CVE-2025-31243,omitempty"`
				Cve202531244 *struct{} `json:"CVE-2025-31244,omitempty"`
				Cve202531245 *struct{} `json:"CVE-2025-31245,omitempty"`
				Cve202531246 *struct{} `json:"CVE-2025-31246,omitempty"`
				Cve202531247 *struct{} `json:"CVE-2025-31247,omitempty"`
				Cve202531248 *struct{} `json:"CVE-2025-31248,omitempty"`
				Cve202531249 *struct{} `json:"CVE-2025-31249,omitempty"`
				Cve202531250 *struct{} `json:"CVE-2025-31250,omitempty"`
				Cve202531251 *struct{} `json:"CVE-2025-31251,omitempty"`
				Cve202531255 *struct{} `json:"CVE-2025-31255,omitempty"`
				Cve202531256 *struct{} `json:"CVE-2025-31256,omitempty"`
				Cve202531257 *struct{} `json:"CVE-2025-31257,omitempty"`
				Cve202531258 *struct{} `json:"CVE-2025-31258,omitempty"`
				Cve202531259 *struct{} `json:"CVE-2025-31259,omitempty"`
				Cve202531260 *struct{} `json:"CVE-2025-31260,omitempty"`
				Cve202531261 *struct{} `json:"CVE-2025-31261,omitempty"`
				Cve202531262 *struct{} `json:"CVE-2025-31262,omitempty"`
				Cve202531263 *struct{} `json:"CVE-2025-31263,omitempty"`
				Cve202531264 *struct{} `json:"CVE-2025-31264,omitempty"`
				Cve202531266 *struct{} `json:"CVE-2025-31266,omitempty"`
				Cve202531268 *struct{} `json:"CVE-2025-31268,omitempty"`
				Cve202531269 *struct{} `json:"CVE-2025-31269,omitempty"`
				Cve202531270 *struct{} `json:"CVE-2025-31270,omitempty"`
				Cve202531271 *struct{} `json:"CVE-2025-31271,omitempty"`
				Cve202531272 *struct{} `json:"CVE-2025-31272,omitempty"`
				Cve202531273 *struct{} `json:"CVE-2025-31273,omitempty"`
				Cve202531275 *struct{} `json:"CVE-2025-31275,omitempty"`
				Cve202531277 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2025-31277,omitempty"`
				Cve202531278 *struct{} `json:"CVE-2025-31278,omitempty"`
				Cve202531279 *struct{} `json:"CVE-2025-31279,omitempty"`
				Cve202531280 *struct{} `json:"CVE-2025-31280,omitempty"`
				Cve202531281 *struct{} `json:"CVE-2025-31281,omitempty"`
				Cve202532462 *struct{} `json:"CVE-2025-32462,omitempty"`
				Cve202540909 *struct{} `json:"CVE-2025-40909,omitempty"`
				Cve202543184 *struct{} `json:"CVE-2025-43184,omitempty"`
				Cve202543185 *struct{} `json:"CVE-2025-43185,omitempty"`
				Cve202543186 *struct{} `json:"CVE-2025-43186,omitempty"`
				Cve202543187 *struct{} `json:"CVE-2025-43187,omitempty"`
				Cve202543188 *struct{} `json:"CVE-2025-43188,omitempty"`
				Cve202543189 *struct{} `json:"CVE-2025-43189,omitempty"`
				Cve202543190 *struct{} `json:"CVE-2025-43190,omitempty"`
				Cve202543191 *struct{} `json:"CVE-2025-43191,omitempty"`
				Cve202543192 *struct{} `json:"CVE-2025-43192,omitempty"`
				Cve202543193 *struct{} `json:"CVE-2025-43193,omitempty"`
				Cve202543194 *struct{} `json:"CVE-2025-43194,omitempty"`
				Cve202543195 *struct{} `json:"CVE-2025-43195,omitempty"`
				Cve202543196 *struct{} `json:"CVE-2025-43196,omitempty"`
				Cve202543197 *struct{} `json:"CVE-2025-43197,omitempty"`
				Cve202543198 *struct{} `json:"CVE-2025-43198,omitempty"`
				Cve202543199 *struct{} `json:"CVE-2025-43199,omitempty"`
				Cve202543200 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2025-43200,omitempty"`
				Cve202543202 *struct{} `json:"CVE-2025-43202,omitempty"`
				Cve202543204 *struct{} `json:"CVE-2025-43204,omitempty"`
				Cve202543205 *struct{} `json:"CVE-2025-43205,omitempty"`
				Cve202543206 *struct{} `json:"CVE-2025-43206,omitempty"`
				Cve202543207 *struct{} `json:"CVE-2025-43207,omitempty"`
				Cve202543208 *struct{} `json:"CVE-2025-43208,omitempty"`
				Cve202543209 *struct{} `json:"CVE-2025-43209,omitempty"`
				Cve202543210 *struct{} `json:"CVE-2025-43210,omitempty"`
				Cve202543211 *struct{} `json:"CVE-2025-43211,omitempty"`
				Cve202543212 *struct{} `json:"CVE-2025-43212,omitempty"`
				Cve202543213 *struct{} `json:"CVE-2025-43213,omitempty"`
				Cve202543214 *struct{} `json:"CVE-2025-43214,omitempty"`
				Cve202543215 *struct{} `json:"CVE-2025-43215,omitempty"`
				Cve202543216 *struct{} `json:"CVE-2025-43216,omitempty"`
				Cve202543218 *struct{} `json:"CVE-2025-43218,omitempty"`
				Cve202543219 *struct{} `json:"CVE-2025-43219,omitempty"`
				Cve202543220 *struct{} `json:"CVE-2025-43220,omitempty"`
				Cve202543221 *struct{} `json:"CVE-2025-43221,omitempty"`
				Cve202543222 *struct{} `json:"CVE-2025-43222,omitempty"`
				Cve202543223 *struct{} `json:"CVE-2025-43223,omitempty"`
				Cve202543224 *struct{} `json:"CVE-2025-43224,omitempty"`
				Cve202543225 *struct{} `json:"CVE-2025-43225,omitempty"`
				Cve202543226 *struct{} `json:"CVE-2025-43226,omitempty"`
				Cve202543227 *struct{} `json:"CVE-2025-43227,omitempty"`
				Cve202543229 *struct{} `json:"CVE-2025-43229,omitempty"`
				Cve202543230 *struct{} `json:"CVE-2025-43230,omitempty"`
				Cve202543231 *struct{} `json:"CVE-2025-43231,omitempty"`
				Cve202543232 *struct{} `json:"CVE-2025-43232,omitempty"`
				Cve202543233 *struct{} `json:"CVE-2025-43233,omitempty"`
				Cve202543234 *struct{} `json:"CVE-2025-43234,omitempty"`
				Cve202543235 *struct{} `json:"CVE-2025-43235,omitempty"`
				Cve202543236 *struct{} `json:"CVE-2025-43236,omitempty"`
				Cve202543237 *struct{} `json:"CVE-2025-43237,omitempty"`
				Cve202543238 *struct{} `json:"CVE-2025-43238,omitempty"`
				Cve202543239 *struct{} `json:"CVE-2025-43239,omitempty"`
				Cve202543240 *struct{} `json:"CVE-2025-43240,omitempty"`
				Cve202543241 *struct{} `json:"CVE-2025-43241,omitempty"`
				Cve202543243 *struct{} `json:"CVE-2025-43243,omitempty"`
				Cve202543244 *struct{} `json:"CVE-2025-43244,omitempty"`
				Cve202543245 *struct{} `json:"CVE-2025-43245,omitempty"`
				Cve202543246 *struct{} `json:"CVE-2025-43246,omitempty"`
				Cve202543247 *struct{} `json:"CVE-2025-43247,omitempty"`
				Cve202543248 *struct{} `json:"CVE-2025-43248,omitempty"`
				Cve202543249 *struct{} `json:"CVE-2025-43249,omitempty"`
				Cve202543250 *struct{} `json:"CVE-2025-43250,omitempty"`
				Cve202543251 *struct{} `json:"CVE-2025-43251,omitempty"`
				Cve202543252 *struct{} `json:"CVE-2025-43252,omitempty"`
				Cve202543253 *struct{} `json:"CVE-2025-43253,omitempty"`
				Cve202543254 *struct{} `json:"CVE-2025-43254,omitempty"`
				Cve202543255 *struct{} `json:"CVE-2025-43255,omitempty"`
				Cve202543256 *struct{} `json:"CVE-2025-43256,omitempty"`
				Cve202543257 *struct{} `json:"CVE-2025-43257,omitempty"`
				Cve202543259 *struct{} `json:"CVE-2025-43259,omitempty"`
				Cve202543260 *struct{} `json:"CVE-2025-43260,omitempty"`
				Cve202543261 *struct{} `json:"CVE-2025-43261,omitempty"`
				Cve202543262 *struct{} `json:"CVE-2025-43262,omitempty"`
				Cve202543264 *struct{} `json:"CVE-2025-43264,omitempty"`
				Cve202543265 *struct{} `json:"CVE-2025-43265,omitempty"`
				Cve202543266 *struct{} `json:"CVE-2025-43266,omitempty"`
				Cve202543267 *struct{} `json:"CVE-2025-43267,omitempty"`
				Cve202543268 *struct{} `json:"CVE-2025-43268,omitempty"`
				Cve202543270 *struct{} `json:"CVE-2025-43270,omitempty"`
				Cve202543272 *struct{} `json:"CVE-2025-43272,omitempty"`
				Cve202543273 *struct{} `json:"CVE-2025-43273,omitempty"`
				Cve202543274 *struct{} `json:"CVE-2025-43274,omitempty"`
				Cve202543275 *struct{} `json:"CVE-2025-43275,omitempty"`
				Cve202543276 *struct{} `json:"CVE-2025-43276,omitempty"`
				Cve202543277 *struct{} `json:"CVE-2025-43277,omitempty"`
				Cve202543278 *struct{} `json:"CVE-2025-43278,omitempty"`
				Cve202543279 *struct{} `json:"CVE-2025-43279,omitempty"`
				Cve202543281 *struct{} `json:"CVE-2025-43281,omitempty"`
				Cve202543282 *struct{} `json:"CVE-2025-43282,omitempty"`
				Cve202543283 *struct{} `json:"CVE-2025-43283,omitempty"`
				Cve202543284 *struct{} `json:"CVE-2025-43284,omitempty"`
				Cve202543285 *struct{} `json:"CVE-2025-43285,omitempty"`
				Cve202543286 *struct{} `json:"CVE-2025-43286,omitempty"`
				Cve202543287 *struct{} `json:"CVE-2025-43287,omitempty"`
				Cve202543288 *struct{} `json:"CVE-2025-43288,omitempty"`
				Cve202543289 *struct{} `json:"CVE-2025-43289,omitempty"`
				Cve202543290 *struct{} `json:"CVE-2025-43290,omitempty"`
				Cve202543291 *struct{} `json:"CVE-2025-43291,omitempty"`
				Cve202543292 *struct{} `json:"CVE-2025-43292,omitempty"`
				Cve202543293 *struct{} `json:"CVE-2025-43293,omitempty"`
				Cve202543294 *struct{} `json:"CVE-2025-43294,omitempty"`
				Cve202543295 *struct{} `json:"CVE-2025-43295,omitempty"`
				Cve202543296 *struct{} `json:"CVE-2025-43296,omitempty"`
				Cve202543297 *struct{} `json:"CVE-2025-43297,omitempty"`
				Cve202543298 *struct{} `json:"CVE-2025-43298,omitempty"`
				Cve202543299 *struct{} `json:"CVE-2025-43299,omitempty"`
				Cve202543300 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2025-43300,omitempty"`
				Cve202543301 *struct{} `json:"CVE-2025-43301,omitempty"`
				Cve202543302 *struct{} `json:"CVE-2025-43302,omitempty"`
				Cve202543303 *struct{} `json:"CVE-2025-43303,omitempty"`
				Cve202543304 *struct{} `json:"CVE-2025-43304,omitempty"`
				Cve202543305 *struct{} `json:"CVE-2025-43305,omitempty"`
				Cve202543306 *struct{} `json:"CVE-2025-43306,omitempty"`
				Cve202543307 *struct{} `json:"CVE-2025-43307,omitempty"`
				Cve202543308 *struct{} `json:"CVE-2025-43308,omitempty"`
				Cve202543310 *struct{} `json:"CVE-2025-43310,omitempty"`
				Cve202543311 *struct{} `json:"CVE-2025-43311,omitempty"`
				Cve202543312 *struct{} `json:"CVE-2025-43312,omitempty"`
				Cve202543313 *struct{} `json:"CVE-2025-43313,omitempty"`
				Cve202543314 *struct{} `json:"CVE-2025-43314,omitempty"`
				Cve202543315 *struct{} `json:"CVE-2025-43315,omitempty"`
				Cve202543316 *struct{} `json:"CVE-2025-43316,omitempty"`
				Cve202543317 *struct{} `json:"CVE-2025-43317,omitempty"`
				Cve202543318 *struct{} `json:"CVE-2025-43318,omitempty"`
				Cve202543319 *struct{} `json:"CVE-2025-43319,omitempty"`
				Cve202543320 *struct{} `json:"CVE-2025-43320,omitempty"`
				Cve202543321 *struct{} `json:"CVE-2025-43321,omitempty"`
				Cve202543322 *struct{} `json:"CVE-2025-43322,omitempty"`
				Cve202543323 *struct{} `json:"CVE-2025-43323,omitempty"`
				Cve202543325 *struct{} `json:"CVE-2025-43325,omitempty"`
				Cve202543326 *struct{} `json:"CVE-2025-43326,omitempty"`
				Cve202543327 *struct{} `json:"CVE-2025-43327,omitempty"`
				Cve202543328 *struct{} `json:"CVE-2025-43328,omitempty"`
				Cve202543329 *struct{} `json:"CVE-2025-43329,omitempty"`
				Cve202543330 *struct{} `json:"CVE-2025-43330,omitempty"`
				Cve202543331 *struct{} `json:"CVE-2025-43331,omitempty"`
				Cve202543332 *struct{} `json:"CVE-2025-43332,omitempty"`
				Cve202543333 *struct{} `json:"CVE-2025-43333,omitempty"`
				Cve202543334 *struct{} `json:"CVE-2025-43334,omitempty"`
				Cve202543335 *struct{} `json:"CVE-2025-43335,omitempty"`
				Cve202543336 *struct{} `json:"CVE-2025-43336,omitempty"`
				Cve202543337 *struct{} `json:"CVE-2025-43337,omitempty"`
				Cve202543338 *struct{} `json:"CVE-2025-43338,omitempty"`
				Cve202543339 *struct{} `json:"CVE-2025-43339,omitempty"`
				Cve202543340 *struct{} `json:"CVE-2025-43340,omitempty"`
				Cve202543341 *struct{} `json:"CVE-2025-43341,omitempty"`
				Cve202543342 *struct{} `json:"CVE-2025-43342,omitempty"`
				Cve202543343 *struct{} `json:"CVE-2025-43343,omitempty"`
				Cve202543344 *struct{} `json:"CVE-2025-43344,omitempty"`
				Cve202543345 *struct{} `json:"CVE-2025-43345,omitempty"`
				Cve202543346 *struct{} `json:"CVE-2025-43346,omitempty"`
				Cve202543347 *struct{} `json:"CVE-2025-43347,omitempty"`
				Cve202543348 *struct{} `json:"CVE-2025-43348,omitempty"`
				Cve202543349 *struct{} `json:"CVE-2025-43349,omitempty"`
				Cve202543351 *struct{} `json:"CVE-2025-43351,omitempty"`
				Cve202543353 *struct{} `json:"CVE-2025-43353,omitempty"`
				Cve202543354 *struct{} `json:"CVE-2025-43354,omitempty"`
				Cve202543355 *struct{} `json:"CVE-2025-43355,omitempty"`
				Cve202543356 *struct{} `json:"CVE-2025-43356,omitempty"`
				Cve202543357 *struct{} `json:"CVE-2025-43357,omitempty"`
				Cve202543358 *struct{} `json:"CVE-2025-43358,omitempty"`
				Cve202543359 *struct{} `json:"CVE-2025-43359,omitempty"`
				Cve202543361 *struct{} `json:"CVE-2025-43361,omitempty"`
				Cve202543364 *struct{} `json:"CVE-2025-43364,omitempty"`
				Cve202543366 *struct{} `json:"CVE-2025-43366,omitempty"`
				Cve202543367 *struct{} `json:"CVE-2025-43367,omitempty"`
				Cve202543368 *struct{} `json:"CVE-2025-43368,omitempty"`
				Cve202543369 *struct{} `json:"CVE-2025-43369,omitempty"`
				Cve202543372 *struct{} `json:"CVE-2025-43372,omitempty"`
				Cve202543373 *struct{} `json:"CVE-2025-43373,omitempty"`
				Cve202543374 *struct{} `json:"CVE-2025-43374,omitempty"`
				Cve202543376 *struct{} `json:"CVE-2025-43376,omitempty"`
				Cve202543377 *struct{} `json:"CVE-2025-43377,omitempty"`
				Cve202543378 *struct{} `json:"CVE-2025-43378,omitempty"`
				Cve202543379 *struct{} `json:"CVE-2025-43379,omitempty"`
				Cve202543380 *struct{} `json:"CVE-2025-43380,omitempty"`
				Cve202543381 *struct{} `json:"CVE-2025-43381,omitempty"`
				Cve202543382 *struct{} `json:"CVE-2025-43382,omitempty"`
				Cve202543383 *struct{} `json:"CVE-2025-43383,omitempty"`
				Cve202543384 *struct{} `json:"CVE-2025-43384,omitempty"`
				Cve202543385 *struct{} `json:"CVE-2025-43385,omitempty"`
				Cve202543386 *struct{} `json:"CVE-2025-43386,omitempty"`
				Cve202543387 *struct{} `json:"CVE-2025-43387,omitempty"`
				Cve202543388 *struct{} `json:"CVE-2025-43388,omitempty"`
				Cve202543389 *struct{} `json:"CVE-2025-43389,omitempty"`
				Cve202543390 *struct{} `json:"CVE-2025-43390,omitempty"`
				Cve202543391 *struct{} `json:"CVE-2025-43391,omitempty"`
				Cve202543392 *struct{} `json:"CVE-2025-43392,omitempty"`
				Cve202543393 *struct{} `json:"CVE-2025-43393,omitempty"`
				Cve202543394 *struct{} `json:"CVE-2025-43394,omitempty"`
				Cve202543395 *struct{} `json:"CVE-2025-43395,omitempty"`
				Cve202543396 *struct{} `json:"CVE-2025-43396,omitempty"`
				Cve202543397 *struct{} `json:"CVE-2025-43397,omitempty"`
				Cve202543398 *struct{} `json:"CVE-2025-43398,omitempty"`
				Cve202543399 *struct{} `json:"CVE-2025-43399,omitempty"`
				Cve202543400 *struct{} `json:"CVE-2025-43400,omitempty"`
				Cve202543401 *struct{} `json:"CVE-2025-43401,omitempty"`
				Cve202543402 *struct{} `json:"CVE-2025-43402,omitempty"`
				Cve202543403 *struct{} `json:"CVE-2025-43403,omitempty"`
				Cve202543404 *struct{} `json:"CVE-2025-43404,omitempty"`
				Cve202543405 *struct{} `json:"CVE-2025-43405,omitempty"`
				Cve202543406 *struct{} `json:"CVE-2025-43406,omitempty"`
				Cve202543407 *struct{} `json:"CVE-2025-43407,omitempty"`
				Cve202543408 *struct{} `json:"CVE-2025-43408,omitempty"`
				Cve202543409 *struct{} `json:"CVE-2025-43409,omitempty"`
				Cve202543410 *struct{} `json:"CVE-2025-43410,omitempty"`
				Cve202543411 *struct{} `json:"CVE-2025-43411,omitempty"`
				Cve202543412 *struct{} `json:"CVE-2025-43412,omitempty"`
				Cve202543413 *struct{} `json:"CVE-2025-43413,omitempty"`
				Cve202543414 *struct{} `json:"CVE-2025-43414,omitempty"`
				Cve202543416 *struct{} `json:"CVE-2025-43416,omitempty"`
				Cve202543417 *struct{} `json:"CVE-2025-43417,omitempty"`
				Cve202543419 *struct{} `json:"CVE-2025-43419,omitempty"`
				Cve202543420 *struct{} `json:"CVE-2025-43420,omitempty"`
				Cve202543421 *struct{} `json:"CVE-2025-43421,omitempty"`
				Cve202543423 *struct{} `json:"CVE-2025-43423,omitempty"`
				Cve202543424 *struct{} `json:"CVE-2025-43424,omitempty"`
				Cve202543425 *struct{} `json:"CVE-2025-43425,omitempty"`
				Cve202543426 *struct{} `json:"CVE-2025-43426,omitempty"`
				Cve202543427 *struct{} `json:"CVE-2025-43427,omitempty"`
				Cve202543428 *struct{} `json:"CVE-2025-43428,omitempty"`
				Cve202543429 *struct{} `json:"CVE-2025-43429,omitempty"`
				Cve202543430 *struct{} `json:"CVE-2025-43430,omitempty"`
				Cve202543431 *struct{} `json:"CVE-2025-43431,omitempty"`
				Cve202543432 *struct{} `json:"CVE-2025-43432,omitempty"`
				Cve202543433 *struct{} `json:"CVE-2025-43433,omitempty"`
				Cve202543434 *struct{} `json:"CVE-2025-43434,omitempty"`
				Cve202543435 *struct{} `json:"CVE-2025-43435,omitempty"`
				Cve202543436 *struct{} `json:"CVE-2025-43436,omitempty"`
				Cve202543438 *struct{} `json:"CVE-2025-43438,omitempty"`
				Cve202543440 *struct{} `json:"CVE-2025-43440,omitempty"`
				Cve202543441 *struct{} `json:"CVE-2025-43441,omitempty"`
				Cve202543443 *struct{} `json:"CVE-2025-43443,omitempty"`
				Cve202543444 *struct{} `json:"CVE-2025-43444,omitempty"`
				Cve202543445 *struct{} `json:"CVE-2025-43445,omitempty"`
				Cve202543446 *struct{} `json:"CVE-2025-43446,omitempty"`
				Cve202543447 *struct{} `json:"CVE-2025-43447,omitempty"`
				Cve202543448 *struct{} `json:"CVE-2025-43448,omitempty"`
				Cve202543451 *struct{} `json:"CVE-2025-43451,omitempty"`
				Cve202543455 *struct{} `json:"CVE-2025-43455,omitempty"`
				Cve202543457 *struct{} `json:"CVE-2025-43457,omitempty"`
				Cve202543458 *struct{} `json:"CVE-2025-43458,omitempty"`
				Cve202543461 *struct{} `json:"CVE-2025-43461,omitempty"`
				Cve202543462 *struct{} `json:"CVE-2025-43462,omitempty"`
				Cve202543463 *struct{} `json:"CVE-2025-43463,omitempty"`
				Cve202543464 *struct{} `json:"CVE-2025-43464,omitempty"`
				Cve202543465 *struct{} `json:"CVE-2025-43465,omitempty"`
				Cve202543466 *struct{} `json:"CVE-2025-43466,omitempty"`
				Cve202543467 *struct{} `json:"CVE-2025-43467,omitempty"`
				Cve202543468 *struct{} `json:"CVE-2025-43468,omitempty"`
				Cve202543469 *struct{} `json:"CVE-2025-43469,omitempty"`
				Cve202543470 *struct{} `json:"CVE-2025-43470,omitempty"`
				Cve202543471 *struct{} `json:"CVE-2025-43471,omitempty"`
				Cve202543472 *struct{} `json:"CVE-2025-43472,omitempty"`
				Cve202543473 *struct{} `json:"CVE-2025-43473,omitempty"`
				Cve202543474 *struct{} `json:"CVE-2025-43474,omitempty"`
				Cve202543476 *struct{} `json:"CVE-2025-43476,omitempty"`
				Cve202543477 *struct{} `json:"CVE-2025-43477,omitempty"`
				Cve202543478 *struct{} `json:"CVE-2025-43478,omitempty"`
				Cve202543479 *struct{} `json:"CVE-2025-43479,omitempty"`
				Cve202543480 *struct{} `json:"CVE-2025-43480,omitempty"`
				Cve202543481 *struct{} `json:"CVE-2025-43481,omitempty"`
				Cve202543482 *struct{} `json:"CVE-2025-43482,omitempty"`
				Cve202543493 *struct{} `json:"CVE-2025-43493,omitempty"`
				Cve202543494 *struct{} `json:"CVE-2025-43494,omitempty"`
				Cve202543496 *struct{} `json:"CVE-2025-43496,omitempty"`
				Cve202543497 *struct{} `json:"CVE-2025-43497,omitempty"`
				Cve202543498 *struct{} `json:"CVE-2025-43498,omitempty"`
				Cve202543499 *struct{} `json:"CVE-2025-43499,omitempty"`
				Cve202543500 *struct{} `json:"CVE-2025-43500,omitempty"`
				Cve202543501 *struct{} `json:"CVE-2025-43501,omitempty"`
				Cve202543502 *struct{} `json:"CVE-2025-43502,omitempty"`
				Cve202543503 *struct{} `json:"CVE-2025-43503,omitempty"`
				Cve202543506 *struct{} `json:"CVE-2025-43506,omitempty"`
				Cve202543507 *struct{} `json:"CVE-2025-43507,omitempty"`
				Cve202543508 *struct{} `json:"CVE-2025-43508,omitempty"`
				Cve202543509 *struct{} `json:"CVE-2025-43509,omitempty"`
				Cve202543510 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2025-43510,omitempty"`
				Cve202543511 *struct{} `json:"CVE-2025-43511,omitempty"`
				Cve202543512 *struct{} `json:"CVE-2025-43512,omitempty"`
				Cve202543513 *struct{} `json:"CVE-2025-43513,omitempty"`
				Cve202543514 *struct{} `json:"CVE-2025-43514,omitempty"`
				Cve202543516 *struct{} `json:"CVE-2025-43516,omitempty"`
				Cve202543517 *struct{} `json:"CVE-2025-43517,omitempty"`
				Cve202543518 *struct{} `json:"CVE-2025-43518,omitempty"`
				Cve202543519 *struct{} `json:"CVE-2025-43519,omitempty"`
				Cve202543520 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2025-43520,omitempty"`
				Cve202543521 *struct{} `json:"CVE-2025-43521,omitempty"`
				Cve202543522 *struct{} `json:"CVE-2025-43522,omitempty"`
				Cve202543523 *struct{} `json:"CVE-2025-43523,omitempty"`
				Cve202543524 *struct{} `json:"CVE-2025-43524,omitempty"`
				Cve202543526 *struct{} `json:"CVE-2025-43526,omitempty"`
				Cve202543527 *struct{} `json:"CVE-2025-43527,omitempty"`
				Cve202543529 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2025-43529,omitempty"`
				Cve202543530 *struct{} `json:"CVE-2025-43530,omitempty"`
				Cve202543531 *struct{} `json:"CVE-2025-43531,omitempty"`
				Cve202543532 *struct{} `json:"CVE-2025-43532,omitempty"`
				Cve202543533 *struct{} `json:"CVE-2025-43533,omitempty"`
				Cve202543535 *struct{} `json:"CVE-2025-43535,omitempty"`
				Cve202543536 *struct{} `json:"CVE-2025-43536,omitempty"`
				Cve202543538 *struct{} `json:"CVE-2025-43538,omitempty"`
				Cve202543539 *struct{} `json:"CVE-2025-43539,omitempty"`
				Cve202543541 *struct{} `json:"CVE-2025-43541,omitempty"`
				Cve202543542 *struct{} `json:"CVE-2025-43542,omitempty"`
				Cve202546276 *struct{} `json:"CVE-2025-46276,omitempty"`
				Cve202546277 *struct{} `json:"CVE-2025-46277,omitempty"`
				Cve202546278 *struct{} `json:"CVE-2025-46278,omitempty"`
				Cve202546279 *struct{} `json:"CVE-2025-46279,omitempty"`
				Cve202546280 *struct{} `json:"CVE-2025-46280,omitempty"`
				Cve202546281 *struct{} `json:"CVE-2025-46281,omitempty"`
				Cve202546282 *struct{} `json:"CVE-2025-46282,omitempty"`
				Cve202546283 *struct{} `json:"CVE-2025-46283,omitempty"`
				Cve202546284 *struct{} `json:"CVE-2025-46284,omitempty"`
				Cve202546285 *struct{} `json:"CVE-2025-46285,omitempty"`
				Cve202546287 *struct{} `json:"CVE-2025-46287,omitempty"`
				Cve202546288 *struct{} `json:"CVE-2025-46288,omitempty"`
				Cve202546289 *struct{} `json:"CVE-2025-46289,omitempty"`
				Cve202546290 *struct{} `json:"CVE-2025-46290,omitempty"`
				Cve202546291 *struct{} `json:"CVE-2025-46291,omitempty"`
				Cve202546293 *struct{} `json:"CVE-2025-46293,omitempty"`
				Cve202546297 *struct{} `json:"CVE-2025-46297,omitempty"`
				Cve202546298 *struct{} `json:"CVE-2025-46298,omitempty"`
				Cve202546299 *struct{} `json:"CVE-2025-46299,omitempty"`
				Cve202546300 *struct{} `json:"CVE-2025-46300,omitempty"`
				Cve202546301 *struct{} `json:"CVE-2025-46301,omitempty"`
				Cve202546302 *struct{} `json:"CVE-2025-46302,omitempty"`
				Cve202546303 *struct{} `json:"CVE-2025-46303,omitempty"`
				Cve202546304 *struct{} `json:"CVE-2025-46304,omitempty"`
				Cve202546305 *struct{} `json:"CVE-2025-46305,omitempty"`
				Cve202546306 *struct{} `json:"CVE-2025-46306,omitempty"`
				Cve202546307 *struct{} `json:"CVE-2025-46307,omitempty"`
				Cve202546308 *struct{} `json:"CVE-2025-46308,omitempty"`
				Cve202546310 *struct{} `json:"CVE-2025-46310,omitempty"`
				Cve202546313 *struct{} `json:"CVE-2025-46313,omitempty"`
				Cve202546315 *struct{} `json:"CVE-2025-46315,omitempty"`
				Cve202546316 *struct{} `json:"CVE-2025-46316,omitempty"`
				Cve202553906 *struct{} `json:"CVE-2025-53906,omitempty"`
				Cve202555753 *struct{} `json:"CVE-2025-55753,omitempty"`
				Cve202558098 *struct{} `json:"CVE-2025-58098,omitempty"`
				Cve20255918  *struct{} `json:"CVE-2025-5918,omitempty"`
				Cve202559375 *struct{} `json:"CVE-2025-59375,omitempty"`
				Cve202559775 *struct{} `json:"CVE-2025-59775,omitempty"`
				Cve20256442  *struct{} `json:"CVE-2025-6442,omitempty"`
				Cve202564505 *struct{} `json:"CVE-2025-64505,omitempty"`
				Cve202565082 *struct{} `json:"CVE-2025-65082,omitempty"`
				Cve20256558  *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2025-6558,omitempty"`
				Cve202566200  *struct{} `json:"CVE-2025-66200,omitempty"`
				Cve20256965   *struct{} `json:"CVE-2025-6965,omitempty"`
				Cve20257424   *struct{} `json:"CVE-2025-7424,omitempty"`
				Cve20257425   *struct{} `json:"CVE-2025-7425,omitempty"`
				Cve20259086   *struct{} `json:"CVE-2025-9086,omitempty"`
				Cve2026111497 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2026-111497,omitempty"`
				Cve2026112410 *struct{} `json:"CVE-2026-112410,omitempty"`
				Cve2026112411 *struct{} `json:"CVE-2026-112411,omitempty"`
				Cve2026112412 *struct{} `json:"CVE-2026-112412,omitempty"`
				Cve2026112413 *struct{} `json:"CVE-2026-112413,omitempty"`
				Cve2026112414 *struct{} `json:"CVE-2026-112414,omitempty"`
				Cve2026112415 *struct{} `json:"CVE-2026-112415,omitempty"`
				Cve2026112416 *struct{} `json:"CVE-2026-112416,omitempty"`
				Cve2026112419 *struct{} `json:"CVE-2026-112419,omitempty"`
				Cve2026112420 *struct{} `json:"CVE-2026-112420,omitempty"`
				Cve2026112421 *struct{} `json:"CVE-2026-112421,omitempty"`
				Cve2026112422 *struct{} `json:"CVE-2026-112422,omitempty"`
				Cve2026112423 *struct{} `json:"CVE-2026-112423,omitempty"`
				Cve2026112424 *struct{} `json:"CVE-2026-112424,omitempty"`
				Cve2026112425 *struct{} `json:"CVE-2026-112425,omitempty"`
				Cve2026112427 *struct{} `json:"CVE-2026-112427,omitempty"`
				Cve2026112428 *struct{} `json:"CVE-2026-112428,omitempty"`
				Cve2026112429 *struct{} `json:"CVE-2026-112429,omitempty"`
				Cve2026112430 *struct{} `json:"CVE-2026-112430,omitempty"`
				Cve2026112431 *struct{} `json:"CVE-2026-112431,omitempty"`
				Cve2026112432 *struct{} `json:"CVE-2026-112432,omitempty"`
				Cve2026112434 *struct{} `json:"CVE-2026-112434,omitempty"`
				Cve2026112435 *struct{} `json:"CVE-2026-112435,omitempty"`
				Cve2026112436 *struct{} `json:"CVE-2026-112436,omitempty"`
				Cve2026112437 *struct{} `json:"CVE-2026-112437,omitempty"`
				Cve2026112438 *struct{} `json:"CVE-2026-112438,omitempty"`
				Cve2026112439 *struct{} `json:"CVE-2026-112439,omitempty"`
				Cve2026112441 *struct{} `json:"CVE-2026-112441,omitempty"`
				Cve2026112442 *struct{} `json:"CVE-2026-112442,omitempty"`
				Cve2026112443 *struct{} `json:"CVE-2026-112443,omitempty"`
				Cve2026112444 *struct{} `json:"CVE-2026-112444,omitempty"`
				Cve2026112445 *struct{} `json:"CVE-2026-112445,omitempty"`
				Cve2026112446 *struct{} `json:"CVE-2026-112446,omitempty"`
				Cve2026112447 *struct{} `json:"CVE-2026-112447,omitempty"`
				Cve2026112448 *struct{} `json:"CVE-2026-112448,omitempty"`
				Cve2026112449 *struct{} `json:"CVE-2026-112449,omitempty"`
				Cve2026112450 *struct{} `json:"CVE-2026-112450,omitempty"`
				Cve2026112451 *struct{} `json:"CVE-2026-112451,omitempty"`
				Cve2026112452 *struct{} `json:"CVE-2026-112452,omitempty"`
				Cve2026112453 *struct{} `json:"CVE-2026-112453,omitempty"`
				Cve2026112454 *struct{} `json:"CVE-2026-112454,omitempty"`
				Cve2026112455 *struct{} `json:"CVE-2026-112455,omitempty"`
				Cve2026112456 *struct{} `json:"CVE-2026-112456,omitempty"`
				Cve2026112457 *struct{} `json:"CVE-2026-112457,omitempty"`
				Cve2026112458 *struct{} `json:"CVE-2026-112458,omitempty"`
				Cve2026112459 *struct{} `json:"CVE-2026-112459,omitempty"`
				Cve2026112460 *struct{} `json:"CVE-2026-112460,omitempty"`
				Cve2026112461 *struct{} `json:"CVE-2026-112461,omitempty"`
				Cve2026112462 *struct{} `json:"CVE-2026-112462,omitempty"`
				Cve2026112463 *struct{} `json:"CVE-2026-112463,omitempty"`
				Cve2026112464 *struct{} `json:"CVE-2026-112464,omitempty"`
				Cve2026112465 *struct{} `json:"CVE-2026-112465,omitempty"`
				Cve2026112466 *struct{} `json:"CVE-2026-112466,omitempty"`
				Cve2026112467 *struct{} `json:"CVE-2026-112467,omitempty"`
				Cve2026112468 *struct{} `json:"CVE-2026-112468,omitempty"`
				Cve2026112469 *struct{} `json:"CVE-2026-112469,omitempty"`
				Cve2026112470 *struct{} `json:"CVE-2026-112470,omitempty"`
				Cve2026112471 *struct{} `json:"CVE-2026-112471,omitempty"`
				Cve2026112473 *struct{} `json:"CVE-2026-112473,omitempty"`
				Cve2026112474 *struct{} `json:"CVE-2026-112474,omitempty"`
				Cve2026112475 *struct{} `json:"CVE-2026-112475,omitempty"`
				Cve2026112476 *struct{} `json:"CVE-2026-112476,omitempty"`
				Cve2026112477 *struct{} `json:"CVE-2026-112477,omitempty"`
				Cve2026112478 *struct{} `json:"CVE-2026-112478,omitempty"`
				Cve2026112479 *struct{} `json:"CVE-2026-112479,omitempty"`
				Cve2026112480 *struct{} `json:"CVE-2026-112480,omitempty"`
				Cve2026112481 *struct{} `json:"CVE-2026-112481,omitempty"`
				Cve2026112482 *struct{} `json:"CVE-2026-112482,omitempty"`
				Cve2026112483 *struct{} `json:"CVE-2026-112483,omitempty"`
				Cve2026112484 *struct{} `json:"CVE-2026-112484,omitempty"`
				Cve2026112485 *struct{} `json:"CVE-2026-112485,omitempty"`
				Cve2026112486 *struct{} `json:"CVE-2026-112486,omitempty"`
				Cve2026112487 *struct{} `json:"CVE-2026-112487,omitempty"`
				Cve2026112488 *struct{} `json:"CVE-2026-112488,omitempty"`
				Cve2026112489 *struct{} `json:"CVE-2026-112489,omitempty"`
				Cve2026112490 *struct{} `json:"CVE-2026-112490,omitempty"`
				Cve2026112491 *struct{} `json:"CVE-2026-112491,omitempty"`
				Cve2026112492 *struct{} `json:"CVE-2026-112492,omitempty"`
				Cve2026112493 *struct{} `json:"CVE-2026-112493,omitempty"`
				Cve2026112494 *struct{} `json:"CVE-2026-112494,omitempty"`
				Cve2026112495 *struct{} `json:"CVE-2026-112495,omitempty"`
				Cve2026112497 *struct{} `json:"CVE-2026-112497,omitempty"`
				Cve2026112498 *struct{} `json:"CVE-2026-112498,omitempty"`
				Cve2026112500 *struct{} `json:"CVE-2026-112500,omitempty"`
				Cve2026112501 *struct{} `json:"CVE-2026-112501,omitempty"`
				Cve2026112502 *struct{} `json:"CVE-2026-112502,omitempty"`
				Cve2026112504 *struct{} `json:"CVE-2026-112504,omitempty"`
				Cve2026112505 *struct{} `json:"CVE-2026-112505,omitempty"`
				Cve2026112506 *struct{} `json:"CVE-2026-112506,omitempty"`
				Cve2026112508 *struct{} `json:"CVE-2026-112508,omitempty"`
				Cve2026112509 *struct{} `json:"CVE-2026-112509,omitempty"`
				Cve2026112510 *struct{} `json:"CVE-2026-112510,omitempty"`
				Cve2026112511 *struct{} `json:"CVE-2026-112511,omitempty"`
				Cve2026112512 *struct{} `json:"CVE-2026-112512,omitempty"`
				Cve2026112513 *struct{} `json:"CVE-2026-112513,omitempty"`
				Cve2026112514 *struct{} `json:"CVE-2026-112514,omitempty"`
				Cve2026112515 *struct{} `json:"CVE-2026-112515,omitempty"`
				Cve2026112516 *struct{} `json:"CVE-2026-112516,omitempty"`
				Cve2026112517 *struct{} `json:"CVE-2026-112517,omitempty"`
				Cve2026112518 *struct{} `json:"CVE-2026-112518,omitempty"`
				Cve2026112519 *struct{} `json:"CVE-2026-112519,omitempty"`
				Cve2026112521 *struct{} `json:"CVE-2026-112521,omitempty"`
				Cve2026112522 *struct{} `json:"CVE-2026-112522,omitempty"`
				Cve2026112523 *struct{} `json:"CVE-2026-112523,omitempty"`
				Cve2026112524 *struct{} `json:"CVE-2026-112524,omitempty"`
				Cve2026112525 *struct{} `json:"CVE-2026-112525,omitempty"`
				Cve2026112526 *struct{} `json:"CVE-2026-112526,omitempty"`
				Cve2026112527 *struct{} `json:"CVE-2026-112527,omitempty"`
				Cve2026112528 *struct{} `json:"CVE-2026-112528,omitempty"`
				Cve2026112529 *struct{} `json:"CVE-2026-112529,omitempty"`
				Cve2026112530 *struct{} `json:"CVE-2026-112530,omitempty"`
				Cve2026112531 *struct{} `json:"CVE-2026-112531,omitempty"`
				Cve2026112532 *struct{} `json:"CVE-2026-112532,omitempty"`
				Cve2026112533 *struct{} `json:"CVE-2026-112533,omitempty"`
				Cve2026112534 *struct{} `json:"CVE-2026-112534,omitempty"`
				Cve2026112535 *struct{} `json:"CVE-2026-112535,omitempty"`
				Cve2026112536 *struct{} `json:"CVE-2026-112536,omitempty"`
				Cve2026112537 *struct{} `json:"CVE-2026-112537,omitempty"`
				Cve2026112538 *struct{} `json:"CVE-2026-112538,omitempty"`
				Cve2026112539 *struct{} `json:"CVE-2026-112539,omitempty"`
				Cve2026112540 *struct{} `json:"CVE-2026-112540,omitempty"`
				Cve2026112541 *struct{} `json:"CVE-2026-112541,omitempty"`
				Cve2026112542 *struct{} `json:"CVE-2026-112542,omitempty"`
				Cve2026112543 *struct{} `json:"CVE-2026-112543,omitempty"`
				Cve2026112544 *struct{} `json:"CVE-2026-112544,omitempty"`
				Cve2026112545 *struct{} `json:"CVE-2026-112545,omitempty"`
				Cve2026112546 *struct{} `json:"CVE-2026-112546,omitempty"`
				Cve2026112548 *struct{} `json:"CVE-2026-112548,omitempty"`
				Cve2026112549 *struct{} `json:"CVE-2026-112549,omitempty"`
				Cve2026112550 *struct{} `json:"CVE-2026-112550,omitempty"`
				Cve2026112551 *struct{} `json:"CVE-2026-112551,omitempty"`
				Cve2026112552 *struct{} `json:"CVE-2026-112552,omitempty"`
				Cve2026112553 *struct{} `json:"CVE-2026-112553,omitempty"`
				Cve2026112554 *struct{} `json:"CVE-2026-112554,omitempty"`
				Cve2026112555 *struct{} `json:"CVE-2026-112555,omitempty"`
				Cve2026112556 *struct{} `json:"CVE-2026-112556,omitempty"`
				Cve2026112557 *struct{} `json:"CVE-2026-112557,omitempty"`
				Cve2026112558 *struct{} `json:"CVE-2026-112558,omitempty"`
				Cve2026112559 *struct{} `json:"CVE-2026-112559,omitempty"`
				Cve2026112560 *struct{} `json:"CVE-2026-112560,omitempty"`
				Cve2026112561 *struct{} `json:"CVE-2026-112561,omitempty"`
				Cve2026112562 *struct{} `json:"CVE-2026-112562,omitempty"`
				Cve2026112563 *struct{} `json:"CVE-2026-112563,omitempty"`
				Cve2026112565 *struct{} `json:"CVE-2026-112565,omitempty"`
				Cve2026112566 *struct{} `json:"CVE-2026-112566,omitempty"`
				Cve2026112567 *struct{} `json:"CVE-2026-112567,omitempty"`
				Cve2026112568 *struct{} `json:"CVE-2026-112568,omitempty"`
				Cve2026112569 *struct{} `json:"CVE-2026-112569,omitempty"`
				Cve2026112570 *struct{} `json:"CVE-2026-112570,omitempty"`
				Cve2026112571 *struct{} `json:"CVE-2026-112571,omitempty"`
				Cve2026112573 *struct{} `json:"CVE-2026-112573,omitempty"`
				Cve2026112574 *struct{} `json:"CVE-2026-112574,omitempty"`
				Cve2026112575 *struct{} `json:"CVE-2026-112575,omitempty"`
				Cve2026112576 *struct{} `json:"CVE-2026-112576,omitempty"`
				Cve2026112577 *struct{} `json:"CVE-2026-112577,omitempty"`
				Cve2026112578 *struct{} `json:"CVE-2026-112578,omitempty"`
				Cve2026112579 *struct{} `json:"CVE-2026-112579,omitempty"`
				Cve2026112580 *struct{} `json:"CVE-2026-112580,omitempty"`
				Cve2026112581 *struct{} `json:"CVE-2026-112581,omitempty"`
				Cve2026112583 *struct{} `json:"CVE-2026-112583,omitempty"`
				Cve2026112584 *struct{} `json:"CVE-2026-112584,omitempty"`
				Cve2026112586 *struct{} `json:"CVE-2026-112586,omitempty"`
				Cve2026112587 *struct{} `json:"CVE-2026-112587,omitempty"`
				Cve2026112588 *struct{} `json:"CVE-2026-112588,omitempty"`
				Cve2026112589 *struct{} `json:"CVE-2026-112589,omitempty"`
				Cve2026112590 *struct{} `json:"CVE-2026-112590,omitempty"`
				Cve2026112591 *struct{} `json:"CVE-2026-112591,omitempty"`
				Cve2026112592 *struct{} `json:"CVE-2026-112592,omitempty"`
				Cve2026112593 *struct{} `json:"CVE-2026-112593,omitempty"`
				Cve2026112595 *struct{} `json:"CVE-2026-112595,omitempty"`
				Cve2026112596 *struct{} `json:"CVE-2026-112596,omitempty"`
				Cve2026112597 *struct{} `json:"CVE-2026-112597,omitempty"`
				Cve2026112599 *struct{} `json:"CVE-2026-112599,omitempty"`
				Cve2026112601 *struct{} `json:"CVE-2026-112601,omitempty"`
				Cve2026112604 *struct{} `json:"CVE-2026-112604,omitempty"`
				Cve2026112606 *struct{} `json:"CVE-2026-112606,omitempty"`
				Cve2026112607 *struct{} `json:"CVE-2026-112607,omitempty"`
				Cve2026112608 *struct{} `json:"CVE-2026-112608,omitempty"`
				Cve2026112610 *struct{} `json:"CVE-2026-112610,omitempty"`
				Cve2026112611 *struct{} `json:"CVE-2026-112611,omitempty"`
				Cve2026112614 *struct{} `json:"CVE-2026-112614,omitempty"`
				Cve2026112615 *struct{} `json:"CVE-2026-112615,omitempty"`
				Cve2026112616 *struct{} `json:"CVE-2026-112616,omitempty"`
				Cve2026112617 *struct{} `json:"CVE-2026-112617,omitempty"`
				Cve2026112619 *struct{} `json:"CVE-2026-112619,omitempty"`
				Cve2026112620 *struct{} `json:"CVE-2026-112620,omitempty"`
				Cve2026112621 *struct{} `json:"CVE-2026-112621,omitempty"`
				Cve2026112622 *struct{} `json:"CVE-2026-112622,omitempty"`
				Cve2026112623 *struct{} `json:"CVE-2026-112623,omitempty"`
				Cve2026112624 *struct{} `json:"CVE-2026-112624,omitempty"`
				Cve2026112625 *struct{} `json:"CVE-2026-112625,omitempty"`
				Cve2026112626 *struct{} `json:"CVE-2026-112626,omitempty"`
				Cve2026112627 *struct{} `json:"CVE-2026-112627,omitempty"`
				Cve2026112628 *struct{} `json:"CVE-2026-112628,omitempty"`
				Cve2026112629 *struct{} `json:"CVE-2026-112629,omitempty"`
				Cve2026112630 *struct{} `json:"CVE-2026-112630,omitempty"`
				Cve2026112631 *struct{} `json:"CVE-2026-112631,omitempty"`
				Cve2026112632 *struct{} `json:"CVE-2026-112632,omitempty"`
				Cve2026112633 *struct{} `json:"CVE-2026-112633,omitempty"`
				Cve2026112634 *struct{} `json:"CVE-2026-112634,omitempty"`
				Cve2026112636 *struct{} `json:"CVE-2026-112636,omitempty"`
				Cve2026112637 *struct{} `json:"CVE-2026-112637,omitempty"`
				Cve2026112638 *struct{} `json:"CVE-2026-112638,omitempty"`
				Cve2026112639 *struct{} `json:"CVE-2026-112639,omitempty"`
				Cve2026112640 *struct{} `json:"CVE-2026-112640,omitempty"`
				Cve2026112641 *struct{} `json:"CVE-2026-112641,omitempty"`
				Cve2026112642 *struct{} `json:"CVE-2026-112642,omitempty"`
				Cve2026112644 *struct{} `json:"CVE-2026-112644,omitempty"`
				Cve2026112645 *struct{} `json:"CVE-2026-112645,omitempty"`
				Cve2026112647 *struct{} `json:"CVE-2026-112647,omitempty"`
				Cve2026112648 *struct{} `json:"CVE-2026-112648,omitempty"`
				Cve2026112649 *struct{} `json:"CVE-2026-112649,omitempty"`
				Cve2026112650 *struct{} `json:"CVE-2026-112650,omitempty"`
				Cve2026112651 *struct{} `json:"CVE-2026-112651,omitempty"`
				Cve2026112652 *struct{} `json:"CVE-2026-112652,omitempty"`
				Cve2026112653 *struct{} `json:"CVE-2026-112653,omitempty"`
				Cve2026112654 *struct{} `json:"CVE-2026-112654,omitempty"`
				Cve2026112655 *struct{} `json:"CVE-2026-112655,omitempty"`
				Cve2026112656 *struct{} `json:"CVE-2026-112656,omitempty"`
				Cve2026112657 *struct{} `json:"CVE-2026-112657,omitempty"`
				Cve2026112658 *struct{} `json:"CVE-2026-112658,omitempty"`
				Cve2026112659 *struct{} `json:"CVE-2026-112659,omitempty"`
				Cve2026112660 *struct{} `json:"CVE-2026-112660,omitempty"`
				Cve2026112661 *struct{} `json:"CVE-2026-112661,omitempty"`
				Cve2026112663 *struct{} `json:"CVE-2026-112663,omitempty"`
				Cve2026112664 *struct{} `json:"CVE-2026-112664,omitempty"`
				Cve2026112665 *struct{} `json:"CVE-2026-112665,omitempty"`
				Cve2026112666 *struct{} `json:"CVE-2026-112666,omitempty"`
				Cve2026112667 *struct{} `json:"CVE-2026-112667,omitempty"`
				Cve2026112668 *struct{} `json:"CVE-2026-112668,omitempty"`
				Cve2026112669 *struct{} `json:"CVE-2026-112669,omitempty"`
				Cve2026112670 *struct{} `json:"CVE-2026-112670,omitempty"`
				Cve2026112671 *struct{} `json:"CVE-2026-112671,omitempty"`
				Cve2026112672 *struct{} `json:"CVE-2026-112672,omitempty"`
				Cve2026112673 *struct{} `json:"CVE-2026-112673,omitempty"`
				Cve2026112674 *struct{} `json:"CVE-2026-112674,omitempty"`
				Cve2026112675 *struct{} `json:"CVE-2026-112675,omitempty"`
				Cve2026112676 *struct{} `json:"CVE-2026-112676,omitempty"`
				Cve2026112677 *struct{} `json:"CVE-2026-112677,omitempty"`
				Cve2026112678 *struct{} `json:"CVE-2026-112678,omitempty"`
				Cve2026112679 *struct{} `json:"CVE-2026-112679,omitempty"`
				Cve2026112680 *struct{} `json:"CVE-2026-112680,omitempty"`
				Cve2026112682 *struct{} `json:"CVE-2026-112682,omitempty"`
				Cve2026112683 *struct{} `json:"CVE-2026-112683,omitempty"`
				Cve2026112684 *struct{} `json:"CVE-2026-112684,omitempty"`
				Cve2026112685 *struct{} `json:"CVE-2026-112685,omitempty"`
				Cve2026112686 *struct{} `json:"CVE-2026-112686,omitempty"`
				Cve2026112688 *struct{} `json:"CVE-2026-112688,omitempty"`
				Cve2026112689 *struct{} `json:"CVE-2026-112689,omitempty"`
				Cve2026112690 *struct{} `json:"CVE-2026-112690,omitempty"`
				Cve2026112693 *struct{} `json:"CVE-2026-112693,omitempty"`
				Cve2026112694 *struct{} `json:"CVE-2026-112694,omitempty"`
				Cve2026112695 *struct{} `json:"CVE-2026-112695,omitempty"`
				Cve2026112696 *struct{} `json:"CVE-2026-112696,omitempty"`
				Cve2026112697 *struct{} `json:"CVE-2026-112697,omitempty"`
				Cve2026112698 *struct{} `json:"CVE-2026-112698,omitempty"`
				Cve2026112699 *struct{} `json:"CVE-2026-112699,omitempty"`
				Cve2026112702 *struct{} `json:"CVE-2026-112702,omitempty"`
				Cve2026112704 *struct{} `json:"CVE-2026-112704,omitempty"`
				Cve2026112705 *struct{} `json:"CVE-2026-112705,omitempty"`
				Cve2026112708 *struct{} `json:"CVE-2026-112708,omitempty"`
				Cve2026113882 *struct{} `json:"CVE-2026-113882,omitempty"`
				Cve2026113884 *struct{} `json:"CVE-2026-113884,omitempty"`
				Cve2026113885 *struct{} `json:"CVE-2026-113885,omitempty"`
				Cve2026113887 *struct{} `json:"CVE-2026-113887,omitempty"`
				Cve2026113888 *struct{} `json:"CVE-2026-113888,omitempty"`
				Cve2026113889 *struct{} `json:"CVE-2026-113889,omitempty"`
				Cve2026113890 *struct{} `json:"CVE-2026-113890,omitempty"`
				Cve2026113891 *struct{} `json:"CVE-2026-113891,omitempty"`
				Cve2026113892 *struct{} `json:"CVE-2026-113892,omitempty"`
				Cve2026113893 *struct{} `json:"CVE-2026-113893,omitempty"`
				Cve2026113894 *struct{} `json:"CVE-2026-113894,omitempty"`
				Cve2026113896 *struct{} `json:"CVE-2026-113896,omitempty"`
				Cve2026113897 *struct{} `json:"CVE-2026-113897,omitempty"`
				Cve2026113898 *struct{} `json:"CVE-2026-113898,omitempty"`
				Cve2026113899 *struct{} `json:"CVE-2026-113899,omitempty"`
				Cve2026113900 *struct{} `json:"CVE-2026-113900,omitempty"`
				Cve2026113901 *struct{} `json:"CVE-2026-113901,omitempty"`
				Cve2026113903 *struct{} `json:"CVE-2026-113903,omitempty"`
				Cve2026113904 *struct{} `json:"CVE-2026-113904,omitempty"`
				Cve2026113907 *struct{} `json:"CVE-2026-113907,omitempty"`
				Cve2026113909 *struct{} `json:"CVE-2026-113909,omitempty"`
				Cve2026113910 *struct{} `json:"CVE-2026-113910,omitempty"`
				Cve2026113911 *struct{} `json:"CVE-2026-113911,omitempty"`
				Cve2026113912 *struct{} `json:"CVE-2026-113912,omitempty"`
				Cve2026113913 *struct{} `json:"CVE-2026-113913,omitempty"`
				Cve2026113915 *struct{} `json:"CVE-2026-113915,omitempty"`
				Cve2026113916 *struct{} `json:"CVE-2026-113916,omitempty"`
				Cve2026113917 *struct{} `json:"CVE-2026-113917,omitempty"`
				Cve2026113918 *struct{} `json:"CVE-2026-113918,omitempty"`
				Cve2026113920 *struct{} `json:"CVE-2026-113920,omitempty"`
				Cve2026113921 *struct{} `json:"CVE-2026-113921,omitempty"`
				Cve2026113923 *struct{} `json:"CVE-2026-113923,omitempty"`
				Cve2026113925 *struct{} `json:"CVE-2026-113925,omitempty"`
				Cve2026113926 *struct{} `json:"CVE-2026-113926,omitempty"`
				Cve2026113927 *struct{} `json:"CVE-2026-113927,omitempty"`
				Cve2026113928 *struct{} `json:"CVE-2026-113928,omitempty"`
				Cve2026113929 *struct{} `json:"CVE-2026-113929,omitempty"`
				Cve2026113930 *struct{} `json:"CVE-2026-113930,omitempty"`
				Cve2026113931 *struct{} `json:"CVE-2026-113931,omitempty"`
				Cve2026113934 *struct{} `json:"CVE-2026-113934,omitempty"`
				Cve2026113935 *struct{} `json:"CVE-2026-113935,omitempty"`
				Cve2026113936 *struct{} `json:"CVE-2026-113936,omitempty"`
				Cve2026113937 *struct{} `json:"CVE-2026-113937,omitempty"`
				Cve2026113938 *struct{} `json:"CVE-2026-113938,omitempty"`
				Cve2026113939 *struct{} `json:"CVE-2026-113939,omitempty"`
				Cve2026113940 *struct{} `json:"CVE-2026-113940,omitempty"`
				Cve2026113941 *struct{} `json:"CVE-2026-113941,omitempty"`
				Cve2026113942 *struct{} `json:"CVE-2026-113942,omitempty"`
				Cve2026113943 *struct{} `json:"CVE-2026-113943,omitempty"`
				Cve2026113944 *struct{} `json:"CVE-2026-113944,omitempty"`
				Cve2026113945 *struct{} `json:"CVE-2026-113945,omitempty"`
				Cve2026113946 *struct{} `json:"CVE-2026-113946,omitempty"`
				Cve2026113947 *struct{} `json:"CVE-2026-113947,omitempty"`
				Cve2026113948 *struct{} `json:"CVE-2026-113948,omitempty"`
				Cve2026113949 *struct{} `json:"CVE-2026-113949,omitempty"`
				Cve2026113950 *struct{} `json:"CVE-2026-113950,omitempty"`
				Cve2026113952 *struct{} `json:"CVE-2026-113952,omitempty"`
				Cve2026113953 *struct{} `json:"CVE-2026-113953,omitempty"`
				Cve2026113959 *struct{} `json:"CVE-2026-113959,omitempty"`
				Cve2026113960 *struct{} `json:"CVE-2026-113960,omitempty"`
				Cve2026113961 *struct{} `json:"CVE-2026-113961,omitempty"`
				Cve2026113962 *struct{} `json:"CVE-2026-113962,omitempty"`
				Cve2026113964 *struct{} `json:"CVE-2026-113964,omitempty"`
				Cve2026113965 *struct{} `json:"CVE-2026-113965,omitempty"`
				Cve2026113968 *struct{} `json:"CVE-2026-113968,omitempty"`
				Cve2026113969 *struct{} `json:"CVE-2026-113969,omitempty"`
				Cve2026113970 *struct{} `json:"CVE-2026-113970,omitempty"`
				Cve2026113973 *struct{} `json:"CVE-2026-113973,omitempty"`
				Cve2026113974 *struct{} `json:"CVE-2026-113974,omitempty"`
				Cve2026113975 *struct{} `json:"CVE-2026-113975,omitempty"`
				Cve2026113977 *struct{} `json:"CVE-2026-113977,omitempty"`
				Cve2026113980 *struct{} `json:"CVE-2026-113980,omitempty"`
				Cve2026113987 *struct{} `json:"CVE-2026-113987,omitempty"`
				Cve2026113988 *struct{} `json:"CVE-2026-113988,omitempty"`
				Cve2026113990 *struct{} `json:"CVE-2026-113990,omitempty"`
				Cve2026113992 *struct{} `json:"CVE-2026-113992,omitempty"`
				Cve2026113993 *struct{} `json:"CVE-2026-113993,omitempty"`
				Cve2026113996 *struct{} `json:"CVE-2026-113996,omitempty"`
				Cve2026113998 *struct{} `json:"CVE-2026-113998,omitempty"`
				Cve2026113999 *struct{} `json:"CVE-2026-113999,omitempty"`
				Cve2026114001 *struct{} `json:"CVE-2026-114001,omitempty"`
				Cve2026114002 *struct{} `json:"CVE-2026-114002,omitempty"`
				Cve2026114003 *struct{} `json:"CVE-2026-114003,omitempty"`
				Cve2026114006 *struct{} `json:"CVE-2026-114006,omitempty"`
				Cve2026114007 *struct{} `json:"CVE-2026-114007,omitempty"`
				Cve2026114008 *struct{} `json:"CVE-2026-114008,omitempty"`
				Cve2026114009 *struct{} `json:"CVE-2026-114009,omitempty"`
				Cve2026114013 *struct{} `json:"CVE-2026-114013,omitempty"`
				Cve2026114014 *struct{} `json:"CVE-2026-114014,omitempty"`
				Cve2026114015 *struct{} `json:"CVE-2026-114015,omitempty"`
				Cve2026114016 *struct{} `json:"CVE-2026-114016,omitempty"`
				Cve2026114017 *struct{} `json:"CVE-2026-114017,omitempty"`
				Cve2026114018 *struct{} `json:"CVE-2026-114018,omitempty"`
				Cve2026114021 *struct{} `json:"CVE-2026-114021,omitempty"`
				Cve2026114022 *struct{} `json:"CVE-2026-114022,omitempty"`
				Cve2026114023 *struct{} `json:"CVE-2026-114023,omitempty"`
				Cve2026114024 *struct{} `json:"CVE-2026-114024,omitempty"`
				Cve2026114025 *struct{} `json:"CVE-2026-114025,omitempty"`
				Cve2026114026 *struct{} `json:"CVE-2026-114026,omitempty"`
				Cve2026114027 *struct{} `json:"CVE-2026-114027,omitempty"`
				Cve2026114028 *struct{} `json:"CVE-2026-114028,omitempty"`
				Cve2026125350 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2026-125350,omitempty"`
				Cve2026132288 *struct{} `json:"CVE-2026-132288,omitempty"`
				Cve2026132289 *struct{} `json:"CVE-2026-132289,omitempty"`
				Cve2026132292 *struct{} `json:"CVE-2026-132292,omitempty"`
				Cve2026132298 *struct{} `json:"CVE-2026-132298,omitempty"`
				Cve2026132301 *struct{} `json:"CVE-2026-132301,omitempty"`
				Cve2026132304 *struct{} `json:"CVE-2026-132304,omitempty"`
				Cve2026132305 *struct{} `json:"CVE-2026-132305,omitempty"`
				Cve2026132306 *struct{} `json:"CVE-2026-132306,omitempty"`
				Cve2026132307 *struct{} `json:"CVE-2026-132307,omitempty"`
				Cve2026132308 *struct{} `json:"CVE-2026-132308,omitempty"`
				Cve2026132309 *struct{} `json:"CVE-2026-132309,omitempty"`
				Cve2026132312 *struct{} `json:"CVE-2026-132312,omitempty"`
				Cve2026132313 *struct{} `json:"CVE-2026-132313,omitempty"`
				Cve2026132314 *struct{} `json:"CVE-2026-132314,omitempty"`
				Cve2026132316 *struct{} `json:"CVE-2026-132316,omitempty"`
				Cve2026132317 *struct{} `json:"CVE-2026-132317,omitempty"`
				Cve2026132318 *struct{} `json:"CVE-2026-132318,omitempty"`
				Cve2026132320 *struct{} `json:"CVE-2026-132320,omitempty"`
				Cve2026132322 *struct{} `json:"CVE-2026-132322,omitempty"`
				Cve2026132323 *struct{} `json:"CVE-2026-132323,omitempty"`
				Cve2026132324 *struct{} `json:"CVE-2026-132324,omitempty"`
				Cve2026132325 *struct{} `json:"CVE-2026-132325,omitempty"`
				Cve2026132327 *struct{} `json:"CVE-2026-132327,omitempty"`
				Cve2026132330 *struct{} `json:"CVE-2026-132330,omitempty"`
				Cve2026132331 *struct{} `json:"CVE-2026-132331,omitempty"`
				Cve2026132332 *struct{} `json:"CVE-2026-132332,omitempty"`
				Cve2026132333 *struct{} `json:"CVE-2026-132333,omitempty"`
				Cve2026132334 *struct{} `json:"CVE-2026-132334,omitempty"`
				Cve2026132335 *struct{} `json:"CVE-2026-132335,omitempty"`
				Cve2026132336 *struct{} `json:"CVE-2026-132336,omitempty"`
				Cve2026132337 *struct{} `json:"CVE-2026-132337,omitempty"`
				Cve2026132338 *struct{} `json:"CVE-2026-132338,omitempty"`
				Cve2026132339 *struct{} `json:"CVE-2026-132339,omitempty"`
				Cve2026132342 *struct{} `json:"CVE-2026-132342,omitempty"`
				Cve2026132343 *struct{} `json:"CVE-2026-132343,omitempty"`
				Cve2026132344 *struct{} `json:"CVE-2026-132344,omitempty"`
				Cve2026132346 *struct{} `json:"CVE-2026-132346,omitempty"`
				Cve2026132348 *struct{} `json:"CVE-2026-132348,omitempty"`
				Cve2026132349 *struct{} `json:"CVE-2026-132349,omitempty"`
				Cve2026132350 *struct{} `json:"CVE-2026-132350,omitempty"`
				Cve2026132352 *struct{} `json:"CVE-2026-132352,omitempty"`
				Cve2026132353 *struct{} `json:"CVE-2026-132353,omitempty"`
				Cve2026132354 *struct{} `json:"CVE-2026-132354,omitempty"`
				Cve2026132355 *struct{} `json:"CVE-2026-132355,omitempty"`
				Cve2026132356 *struct{} `json:"CVE-2026-132356,omitempty"`
				Cve2026132357 *struct{} `json:"CVE-2026-132357,omitempty"`
				Cve2026132358 *struct{} `json:"CVE-2026-132358,omitempty"`
				Cve2026132360 *struct{} `json:"CVE-2026-132360,omitempty"`
				Cve2026132361 *struct{} `json:"CVE-2026-132361,omitempty"`
				Cve2026132362 *struct{} `json:"CVE-2026-132362,omitempty"`
				Cve2026132364 *struct{} `json:"CVE-2026-132364,omitempty"`
				Cve2026132365 *struct{} `json:"CVE-2026-132365,omitempty"`
				Cve2026132366 *struct{} `json:"CVE-2026-132366,omitempty"`
				Cve2026132367 *struct{} `json:"CVE-2026-132367,omitempty"`
				Cve2026132368 *struct{} `json:"CVE-2026-132368,omitempty"`
				Cve2026132369 *struct{} `json:"CVE-2026-132369,omitempty"`
				Cve2026132370 *struct{} `json:"CVE-2026-132370,omitempty"`
				Cve2026132374 *struct{} `json:"CVE-2026-132374,omitempty"`
				Cve2026132375 *struct{} `json:"CVE-2026-132375,omitempty"`
				Cve2026132382 *struct{} `json:"CVE-2026-132382,omitempty"`
				Cve2026132386 *struct{} `json:"CVE-2026-132386,omitempty"`
				Cve2026132387 *struct{} `json:"CVE-2026-132387,omitempty"`
				Cve2026132399 *struct{} `json:"CVE-2026-132399,omitempty"`
				Cve2026132400 *struct{} `json:"CVE-2026-132400,omitempty"`
				Cve2026132401 *struct{} `json:"CVE-2026-132401,omitempty"`
				Cve2026132402 *struct{} `json:"CVE-2026-132402,omitempty"`
				Cve2026132403 *struct{} `json:"CVE-2026-132403,omitempty"`
				Cve2026132404 *struct{} `json:"CVE-2026-132404,omitempty"`
				Cve2026132405 *struct{} `json:"CVE-2026-132405,omitempty"`
				Cve2026132406 *struct{} `json:"CVE-2026-132406,omitempty"`
				Cve2026132407 *struct{} `json:"CVE-2026-132407,omitempty"`
				Cve2026132408 *struct{} `json:"CVE-2026-132408,omitempty"`
				Cve2026132409 *struct{} `json:"CVE-2026-132409,omitempty"`
				Cve2026132410 *struct{} `json:"CVE-2026-132410,omitempty"`
				Cve2026132411 *struct{} `json:"CVE-2026-132411,omitempty"`
				Cve2026132412 *struct{} `json:"CVE-2026-132412,omitempty"`
				Cve2026132414 *struct{} `json:"CVE-2026-132414,omitempty"`
				Cve2026132415 *struct{} `json:"CVE-2026-132415,omitempty"`
				Cve2026132416 *struct{} `json:"CVE-2026-132416,omitempty"`
				Cve2026132418 *struct{} `json:"CVE-2026-132418,omitempty"`
				Cve2026132420 *struct{} `json:"CVE-2026-132420,omitempty"`
				Cve2026132421 *struct{} `json:"CVE-2026-132421,omitempty"`
				Cve2026132424 *struct{} `json:"CVE-2026-132424,omitempty"`
				Cve2026132426 *struct{} `json:"CVE-2026-132426,omitempty"`
				Cve2026132427 *struct{} `json:"CVE-2026-132427,omitempty"`
				Cve2026132429 *struct{} `json:"CVE-2026-132429,omitempty"`
				Cve2026132430 *struct{} `json:"CVE-2026-132430,omitempty"`
				Cve2026132434 *struct{} `json:"CVE-2026-132434,omitempty"`
				Cve2026132436 *struct{} `json:"CVE-2026-132436,omitempty"`
				Cve2026132437 *struct{} `json:"CVE-2026-132437,omitempty"`
				Cve2026132438 *struct{} `json:"CVE-2026-132438,omitempty"`
				Cve2026132439 *struct{} `json:"CVE-2026-132439,omitempty"`
				Cve2026132441 *struct{} `json:"CVE-2026-132441,omitempty"`
				Cve2026132442 *struct{} `json:"CVE-2026-132442,omitempty"`
				Cve2026132443 *struct{} `json:"CVE-2026-132443,omitempty"`
				Cve2026132444 *struct{} `json:"CVE-2026-132444,omitempty"`
				Cve2026132445 *struct{} `json:"CVE-2026-132445,omitempty"`
				Cve2026132447 *struct{} `json:"CVE-2026-132447,omitempty"`
				Cve2026132448 *struct{} `json:"CVE-2026-132448,omitempty"`
				Cve2026132450 *struct{} `json:"CVE-2026-132450,omitempty"`
				Cve2026132452 *struct{} `json:"CVE-2026-132452,omitempty"`
				Cve2026132453 *struct{} `json:"CVE-2026-132453,omitempty"`
				Cve2026132454 *struct{} `json:"CVE-2026-132454,omitempty"`
				Cve2026132456 *struct{} `json:"CVE-2026-132456,omitempty"`
				Cve2026132457 *struct{} `json:"CVE-2026-132457,omitempty"`
				Cve2026132458 *struct{} `json:"CVE-2026-132458,omitempty"`
				Cve2026132459 *struct{} `json:"CVE-2026-132459,omitempty"`
				Cve2026132460 *struct{} `json:"CVE-2026-132460,omitempty"`
				Cve2026132463 *struct{} `json:"CVE-2026-132463,omitempty"`
				Cve2026132464 *struct{} `json:"CVE-2026-132464,omitempty"`
				Cve2026132465 *struct{} `json:"CVE-2026-132465,omitempty"`
				Cve2026132466 *struct{} `json:"CVE-2026-132466,omitempty"`
				Cve2026132467 *struct{} `json:"CVE-2026-132467,omitempty"`
				Cve2026132470 *struct{} `json:"CVE-2026-132470,omitempty"`
				Cve2026132471 *struct{} `json:"CVE-2026-132471,omitempty"`
				Cve2026132473 *struct{} `json:"CVE-2026-132473,omitempty"`
				Cve2026132474 *struct{} `json:"CVE-2026-132474,omitempty"`
				Cve2026132475 *struct{} `json:"CVE-2026-132475,omitempty"`
				Cve2026132477 *struct{} `json:"CVE-2026-132477,omitempty"`
				Cve2026132480 *struct{} `json:"CVE-2026-132480,omitempty"`
				Cve2026132483 *struct{} `json:"CVE-2026-132483,omitempty"`
				Cve2026132484 *struct{} `json:"CVE-2026-132484,omitempty"`
				Cve2026132485 *struct{} `json:"CVE-2026-132485,omitempty"`
				Cve2026132486 *struct{} `json:"CVE-2026-132486,omitempty"`
				Cve2026132487 *struct{} `json:"CVE-2026-132487,omitempty"`
				Cve2026132488 *struct{} `json:"CVE-2026-132488,omitempty"`
				Cve2026132490 *struct{} `json:"CVE-2026-132490,omitempty"`
				Cve2026132491 *struct{} `json:"CVE-2026-132491,omitempty"`
				Cve2026132508 *struct{} `json:"CVE-2026-132508,omitempty"`
				Cve2026132509 *struct{} `json:"CVE-2026-132509,omitempty"`
				Cve2026132510 *struct{} `json:"CVE-2026-132510,omitempty"`
				Cve2026132511 *struct{} `json:"CVE-2026-132511,omitempty"`
				Cve2026132512 *struct{} `json:"CVE-2026-132512,omitempty"`
				Cve2026132513 *struct{} `json:"CVE-2026-132513,omitempty"`
				Cve2026132514 *struct{} `json:"CVE-2026-132514,omitempty"`
				Cve2026132515 *struct{} `json:"CVE-2026-132515,omitempty"`
				Cve2026132517 *struct{} `json:"CVE-2026-132517,omitempty"`
				Cve2026132518 *struct{} `json:"CVE-2026-132518,omitempty"`
				Cve2026132519 *struct{} `json:"CVE-2026-132519,omitempty"`
				Cve2026132520 *struct{} `json:"CVE-2026-132520,omitempty"`
				Cve2026132521 *struct{} `json:"CVE-2026-132521,omitempty"`
				Cve2026132522 *struct{} `json:"CVE-2026-132522,omitempty"`
				Cve2026132524 *struct{} `json:"CVE-2026-132524,omitempty"`
				Cve2026132525 *struct{} `json:"CVE-2026-132525,omitempty"`
				Cve2026132526 *struct{} `json:"CVE-2026-132526,omitempty"`
				Cve2026132527 *struct{} `json:"CVE-2026-132527,omitempty"`
				Cve2026132528 *struct{} `json:"CVE-2026-132528,omitempty"`
				Cve2026132530 *struct{} `json:"CVE-2026-132530,omitempty"`
				Cve2026132531 *struct{} `json:"CVE-2026-132531,omitempty"`
				Cve2026132533 *struct{} `json:"CVE-2026-132533,omitempty"`
				Cve2026132534 *struct{} `json:"CVE-2026-132534,omitempty"`
				Cve2026132537 *struct{} `json:"CVE-2026-132537,omitempty"`
				Cve2026132539 *struct{} `json:"CVE-2026-132539,omitempty"`
				Cve2026132542 *struct{} `json:"CVE-2026-132542,omitempty"`
				Cve2026132543 *struct{} `json:"CVE-2026-132543,omitempty"`
				Cve2026132544 *struct{} `json:"CVE-2026-132544,omitempty"`
				Cve2026132546 *struct{} `json:"CVE-2026-132546,omitempty"`
				Cve2026132549 *struct{} `json:"CVE-2026-132549,omitempty"`
				Cve2026132551 *struct{} `json:"CVE-2026-132551,omitempty"`
				Cve2026132552 *struct{} `json:"CVE-2026-132552,omitempty"`
				Cve2026132553 *struct{} `json:"CVE-2026-132553,omitempty"`
				Cve2026132554 *struct{} `json:"CVE-2026-132554,omitempty"`
				Cve2026132555 *struct{} `json:"CVE-2026-132555,omitempty"`
				Cve2026132556 *struct{} `json:"CVE-2026-132556,omitempty"`
				Cve2026132557 *struct{} `json:"CVE-2026-132557,omitempty"`
				Cve2026145375 *struct{} `json:"CVE-2026-145375,omitempty"`
				Cve2026145376 *struct{} `json:"CVE-2026-145376,omitempty"`
				Cve2026145377 *struct{} `json:"CVE-2026-145377,omitempty"`
				Cve2026145378 *struct{} `json:"CVE-2026-145378,omitempty"`
				Cve2026145379 *struct{} `json:"CVE-2026-145379,omitempty"`
				Cve2026145380 *struct{} `json:"CVE-2026-145380,omitempty"`
				Cve2026145381 *struct{} `json:"CVE-2026-145381,omitempty"`
				Cve2026145383 *struct{} `json:"CVE-2026-145383,omitempty"`
				Cve2026145385 *struct{} `json:"CVE-2026-145385,omitempty"`
				Cve2026145386 *struct{} `json:"CVE-2026-145386,omitempty"`
				Cve2026145387 *struct{} `json:"CVE-2026-145387,omitempty"`
				Cve2026145389 *struct{} `json:"CVE-2026-145389,omitempty"`
				Cve2026145390 *struct{} `json:"CVE-2026-145390,omitempty"`
				Cve2026145391 *struct{} `json:"CVE-2026-145391,omitempty"`
				Cve2026145392 *struct{} `json:"CVE-2026-145392,omitempty"`
				Cve2026145393 *struct{} `json:"CVE-2026-145393,omitempty"`
				Cve2026145396 *struct{} `json:"CVE-2026-145396,omitempty"`
				Cve2026145397 *struct{} `json:"CVE-2026-145397,omitempty"`
				Cve2026145398 *struct{} `json:"CVE-2026-145398,omitempty"`
				Cve2026145400 *struct{} `json:"CVE-2026-145400,omitempty"`
				Cve2026145401 *struct{} `json:"CVE-2026-145401,omitempty"`
				Cve2026145402 *struct{} `json:"CVE-2026-145402,omitempty"`
				Cve2026145403 *struct{} `json:"CVE-2026-145403,omitempty"`
				Cve2026145404 *struct{} `json:"CVE-2026-145404,omitempty"`
				Cve2026145405 *struct{} `json:"CVE-2026-145405,omitempty"`
				Cve2026145406 *struct{} `json:"CVE-2026-145406,omitempty"`
				Cve2026145407 *struct{} `json:"CVE-2026-145407,omitempty"`
				Cve2026145409 *struct{} `json:"CVE-2026-145409,omitempty"`
				Cve2026145410 *struct{} `json:"CVE-2026-145410,omitempty"`
				Cve2026145411 *struct{} `json:"CVE-2026-145411,omitempty"`
				Cve2026145412 *struct{} `json:"CVE-2026-145412,omitempty"`
				Cve2026145415 *struct{} `json:"CVE-2026-145415,omitempty"`
				Cve2026145416 *struct{} `json:"CVE-2026-145416,omitempty"`
				Cve2026145417 *struct{} `json:"CVE-2026-145417,omitempty"`
				Cve2026145419 *struct{} `json:"CVE-2026-145419,omitempty"`
				Cve2026145420 *struct{} `json:"CVE-2026-145420,omitempty"`
				Cve2026145421 *struct{} `json:"CVE-2026-145421,omitempty"`
				Cve2026145424 *struct{} `json:"CVE-2026-145424,omitempty"`
				Cve2026145426 *struct{} `json:"CVE-2026-145426,omitempty"`
				Cve2026145427 *struct{} `json:"CVE-2026-145427,omitempty"`
				Cve2026145430 *struct{} `json:"CVE-2026-145430,omitempty"`
				Cve2026145436 *struct{} `json:"CVE-2026-145436,omitempty"`
				Cve2026145439 *struct{} `json:"CVE-2026-145439,omitempty"`
				Cve2026145441 *struct{} `json:"CVE-2026-145441,omitempty"`
				Cve2026145442 *struct{} `json:"CVE-2026-145442,omitempty"`
				Cve20261837   *struct{} `json:"CVE-2026-1837,omitempty"`
				Cve202620601  *struct{} `json:"CVE-2026-20601,omitempty"`
				Cve202620602  *struct{} `json:"CVE-2026-20602,omitempty"`
				Cve202620603  *struct{} `json:"CVE-2026-20603,omitempty"`
				Cve202620605  *struct{} `json:"CVE-2026-20605,omitempty"`
				Cve202620606  *struct{} `json:"CVE-2026-20606,omitempty"`
				Cve202620607  *struct{} `json:"CVE-2026-20607,omitempty"`
				Cve202620608  *struct{} `json:"CVE-2026-20608,omitempty"`
				Cve202620609  *struct{} `json:"CVE-2026-20609,omitempty"`
				Cve202620610  *struct{} `json:"CVE-2026-20610,omitempty"`
				Cve202620611  *struct{} `json:"CVE-2026-20611,omitempty"`
				Cve202620612  *struct{} `json:"CVE-2026-20612,omitempty"`
				Cve202620614  *struct{} `json:"CVE-2026-20614,omitempty"`
				Cve202620615  *struct{} `json:"CVE-2026-20615,omitempty"`
				Cve202620616  *struct{} `json:"CVE-2026-20616,omitempty"`
				Cve202620617  *struct{} `json:"CVE-2026-20617,omitempty"`
				Cve202620618  *struct{} `json:"CVE-2026-20618,omitempty"`
				Cve202620619  *struct{} `json:"CVE-2026-20619,omitempty"`
				Cve202620620  *struct{} `json:"CVE-2026-20620,omitempty"`
				Cve202620621  *struct{} `json:"CVE-2026-20621,omitempty"`
				Cve202620622  *struct{} `json:"CVE-2026-20622,omitempty"`
				Cve202620623  *struct{} `json:"CVE-2026-20623,omitempty"`
				Cve202620624  *struct{} `json:"CVE-2026-20624,omitempty"`
				Cve202620625  *struct{} `json:"CVE-2026-20625,omitempty"`
				Cve202620626  *struct{} `json:"CVE-2026-20626,omitempty"`
				Cve202620627  *struct{} `json:"CVE-2026-20627,omitempty"`
				Cve202620628  *struct{} `json:"CVE-2026-20628,omitempty"`
				Cve202620629  *struct{} `json:"CVE-2026-20629,omitempty"`
				Cve202620630  *struct{} `json:"CVE-2026-20630,omitempty"`
				Cve202620631  *struct{} `json:"CVE-2026-20631,omitempty"`
				Cve202620632  *struct{} `json:"CVE-2026-20632,omitempty"`
				Cve202620633  *struct{} `json:"CVE-2026-20633,omitempty"`
				Cve202620634  *struct{} `json:"CVE-2026-20634,omitempty"`
				Cve202620635  *struct{} `json:"CVE-2026-20635,omitempty"`
				Cve202620636  *struct{} `json:"CVE-2026-20636,omitempty"`
				Cve202620637  *struct{} `json:"CVE-2026-20637,omitempty"`
				Cve202620639  *struct{} `json:"CVE-2026-20639,omitempty"`
				Cve202620641  *struct{} `json:"CVE-2026-20641,omitempty"`
				Cve202620643  *struct{} `json:"CVE-2026-20643,omitempty"`
				Cve202620644  *struct{} `json:"CVE-2026-20644,omitempty"`
				Cve202620646  *struct{} `json:"CVE-2026-20646,omitempty"`
				Cve202620647  *struct{} `json:"CVE-2026-20647,omitempty"`
				Cve202620648  *struct{} `json:"CVE-2026-20648,omitempty"`
				Cve202620649  *struct{} `json:"CVE-2026-20649,omitempty"`
				Cve202620650  *struct{} `json:"CVE-2026-20650,omitempty"`
				Cve202620651  *struct{} `json:"CVE-2026-20651,omitempty"`
				Cve202620652  *struct{} `json:"CVE-2026-20652,omitempty"`
				Cve202620653  *struct{} `json:"CVE-2026-20653,omitempty"`
				Cve202620654  *struct{} `json:"CVE-2026-20654,omitempty"`
				Cve202620656  *struct{} `json:"CVE-2026-20656,omitempty"`
				Cve202620657  *struct{} `json:"CVE-2026-20657,omitempty"`
				Cve202620658  *struct{} `json:"CVE-2026-20658,omitempty"`
				Cve202620660  *struct{} `json:"CVE-2026-20660,omitempty"`
				Cve202620662  *struct{} `json:"CVE-2026-20662,omitempty"`
				Cve202620664  *struct{} `json:"CVE-2026-20664,omitempty"`
				Cve202620665  *struct{} `json:"CVE-2026-20665,omitempty"`
				Cve202620666  *struct{} `json:"CVE-2026-20666,omitempty"`
				Cve202620667  *struct{} `json:"CVE-2026-20667,omitempty"`
				Cve202620668  *struct{} `json:"CVE-2026-20668,omitempty"`
				Cve202620669  *struct{} `json:"CVE-2026-20669,omitempty"`
				Cve202620670  *struct{} `json:"CVE-2026-20670,omitempty"`
				Cve202620671  *struct{} `json:"CVE-2026-20671,omitempty"`
				Cve202620672  *struct{} `json:"CVE-2026-20672,omitempty"`
				Cve202620673  *struct{} `json:"CVE-2026-20673,omitempty"`
				Cve202620675  *struct{} `json:"CVE-2026-20675,omitempty"`
				Cve202620676  *struct{} `json:"CVE-2026-20676,omitempty"`
				Cve202620677  *struct{} `json:"CVE-2026-20677,omitempty"`
				Cve202620679  *struct{} `json:"CVE-2026-20679,omitempty"`
				Cve202620680  *struct{} `json:"CVE-2026-20680,omitempty"`
				Cve202620681  *struct{} `json:"CVE-2026-20681,omitempty"`
				Cve202620683  *struct{} `json:"CVE-2026-20683,omitempty"`
				Cve202620684  *struct{} `json:"CVE-2026-20684,omitempty"`
				Cve202620687  *struct{} `json:"CVE-2026-20687,omitempty"`
				Cve202620688  *struct{} `json:"CVE-2026-20688,omitempty"`
				Cve202620690  *struct{} `json:"CVE-2026-20690,omitempty"`
				Cve202620691  *struct{} `json:"CVE-2026-20691,omitempty"`
				Cve202620692  *struct{} `json:"CVE-2026-20692,omitempty"`
				Cve202620693  *struct{} `json:"CVE-2026-20693,omitempty"`
				Cve202620694  *struct{} `json:"CVE-2026-20694,omitempty"`
				Cve202620695  *struct{} `json:"CVE-2026-20695,omitempty"`
				Cve202620696  *struct{} `json:"CVE-2026-20696,omitempty"`
				Cve202620697  *struct{} `json:"CVE-2026-20697,omitempty"`
				Cve202620698  *struct{} `json:"CVE-2026-20698,omitempty"`
				Cve202620699  *struct{} `json:"CVE-2026-20699,omitempty"`
				Cve202620700  *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2026-20700,omitempty"`
				Cve202620701 *struct{} `json:"CVE-2026-20701,omitempty"`
				Cve202623918 *struct{} `json:"CVE-2026-23918,omitempty"`
				Cve202628816 *struct{} `json:"CVE-2026-28816,omitempty"`
				Cve202628817 *struct{} `json:"CVE-2026-28817,omitempty"`
				Cve202628818 *struct{} `json:"CVE-2026-28818,omitempty"`
				Cve202628819 *struct{} `json:"CVE-2026-28819,omitempty"`
				Cve202628820 *struct{} `json:"CVE-2026-28820,omitempty"`
				Cve202628821 *struct{} `json:"CVE-2026-28821,omitempty"`
				Cve202628822 *struct{} `json:"CVE-2026-28822,omitempty"`
				Cve202628823 *struct{} `json:"CVE-2026-28823,omitempty"`
				Cve202628824 *struct{} `json:"CVE-2026-28824,omitempty"`
				Cve202628825 *struct{} `json:"CVE-2026-28825,omitempty"`
				Cve202628826 *struct{} `json:"CVE-2026-28826,omitempty"`
				Cve202628827 *struct{} `json:"CVE-2026-28827,omitempty"`
				Cve202628828 *struct{} `json:"CVE-2026-28828,omitempty"`
				Cve202628829 *struct{} `json:"CVE-2026-28829,omitempty"`
				Cve202628830 *struct{} `json:"CVE-2026-28830,omitempty"`
				Cve202628831 *struct{} `json:"CVE-2026-28831,omitempty"`
				Cve202628832 *struct{} `json:"CVE-2026-28832,omitempty"`
				Cve202628833 *struct{} `json:"CVE-2026-28833,omitempty"`
				Cve202628834 *struct{} `json:"CVE-2026-28834,omitempty"`
				Cve202628835 *struct{} `json:"CVE-2026-28835,omitempty"`
				Cve202628836 *struct{} `json:"CVE-2026-28836,omitempty"`
				Cve202628837 *struct{} `json:"CVE-2026-28837,omitempty"`
				Cve202628838 *struct{} `json:"CVE-2026-28838,omitempty"`
				Cve202628839 *struct{} `json:"CVE-2026-28839,omitempty"`
				Cve202628840 *struct{} `json:"CVE-2026-28840,omitempty"`
				Cve202628841 *struct{} `json:"CVE-2026-28841,omitempty"`
				Cve202628842 *struct{} `json:"CVE-2026-28842,omitempty"`
				Cve202628844 *struct{} `json:"CVE-2026-28844,omitempty"`
				Cve202628845 *struct{} `json:"CVE-2026-28845,omitempty"`
				Cve202628846 *struct{} `json:"CVE-2026-28846,omitempty"`
				Cve202628847 *struct{} `json:"CVE-2026-28847,omitempty"`
				Cve202628848 *struct{} `json:"CVE-2026-28848,omitempty"`
				Cve202628849 *struct{} `json:"CVE-2026-28849,omitempty"`
				Cve202628850 *struct{} `json:"CVE-2026-28850,omitempty"`
				Cve202628852 *struct{} `json:"CVE-2026-28852,omitempty"`
				Cve202628853 *struct{} `json:"CVE-2026-28853,omitempty"`
				Cve202628854 *struct{} `json:"CVE-2026-28854,omitempty"`
				Cve202628855 *struct{} `json:"CVE-2026-28855,omitempty"`
				Cve202628857 *struct{} `json:"CVE-2026-28857,omitempty"`
				Cve202628859 *struct{} `json:"CVE-2026-28859,omitempty"`
				Cve202628860 *struct{} `json:"CVE-2026-28860,omitempty"`
				Cve202628861 *struct{} `json:"CVE-2026-28861,omitempty"`
				Cve202628862 *struct{} `json:"CVE-2026-28862,omitempty"`
				Cve202628864 *struct{} `json:"CVE-2026-28864,omitempty"`
				Cve202628865 *struct{} `json:"CVE-2026-28865,omitempty"`
				Cve202628866 *struct{} `json:"CVE-2026-28866,omitempty"`
				Cve202628867 *struct{} `json:"CVE-2026-28867,omitempty"`
				Cve202628868 *struct{} `json:"CVE-2026-28868,omitempty"`
				Cve202628870 *struct{} `json:"CVE-2026-28870,omitempty"`
				Cve202628871 *struct{} `json:"CVE-2026-28871,omitempty"`
				Cve202628876 *struct{} `json:"CVE-2026-28876,omitempty"`
				Cve202628877 *struct{} `json:"CVE-2026-28877,omitempty"`
				Cve202628878 *struct{} `json:"CVE-2026-28878,omitempty"`
				Cve202628879 *struct{} `json:"CVE-2026-28879,omitempty"`
				Cve202628880 *struct{} `json:"CVE-2026-28880,omitempty"`
				Cve202628881 *struct{} `json:"CVE-2026-28881,omitempty"`
				Cve202628882 *struct{} `json:"CVE-2026-28882,omitempty"`
				Cve202628883 *struct{} `json:"CVE-2026-28883,omitempty"`
				Cve202628886 *struct{} `json:"CVE-2026-28886,omitempty"`
				Cve202628888 *struct{} `json:"CVE-2026-28888,omitempty"`
				Cve202628891 *struct{} `json:"CVE-2026-28891,omitempty"`
				Cve202628892 *struct{} `json:"CVE-2026-28892,omitempty"`
				Cve202628893 *struct{} `json:"CVE-2026-28893,omitempty"`
				Cve202628894 *struct{} `json:"CVE-2026-28894,omitempty"`
				Cve202628896 *struct{} `json:"CVE-2026-28896,omitempty"`
				Cve202628897 *struct{} `json:"CVE-2026-28897,omitempty"`
				Cve202628899 *struct{} `json:"CVE-2026-28899,omitempty"`
				Cve202628900 *struct{} `json:"CVE-2026-28900,omitempty"`
				Cve202628901 *struct{} `json:"CVE-2026-28901,omitempty"`
				Cve202628902 *struct{} `json:"CVE-2026-28902,omitempty"`
				Cve202628903 *struct{} `json:"CVE-2026-28903,omitempty"`
				Cve202628904 *struct{} `json:"CVE-2026-28904,omitempty"`
				Cve202628905 *struct{} `json:"CVE-2026-28905,omitempty"`
				Cve202628906 *struct{} `json:"CVE-2026-28906,omitempty"`
				Cve202628907 *struct{} `json:"CVE-2026-28907,omitempty"`
				Cve202628908 *struct{} `json:"CVE-2026-28908,omitempty"`
				Cve202628910 *struct{} `json:"CVE-2026-28910,omitempty"`
				Cve202628911 *struct{} `json:"CVE-2026-28911,omitempty"`
				Cve202628912 *struct{} `json:"CVE-2026-28912,omitempty"`
				Cve202628913 *struct{} `json:"CVE-2026-28913,omitempty"`
				Cve202628914 *struct{} `json:"CVE-2026-28914,omitempty"`
				Cve202628915 *struct{} `json:"CVE-2026-28915,omitempty"`
				Cve202628917 *struct{} `json:"CVE-2026-28917,omitempty"`
				Cve202628918 *struct{} `json:"CVE-2026-28918,omitempty"`
				Cve202628919 *struct{} `json:"CVE-2026-28919,omitempty"`
				Cve202628920 *struct{} `json:"CVE-2026-28920,omitempty"`
				Cve202628922 *struct{} `json:"CVE-2026-28922,omitempty"`
				Cve202628923 *struct{} `json:"CVE-2026-28923,omitempty"`
				Cve202628924 *struct{} `json:"CVE-2026-28924,omitempty"`
				Cve202628925 *struct{} `json:"CVE-2026-28925,omitempty"`
				Cve202628926 *struct{} `json:"CVE-2026-28926,omitempty"`
				Cve202628928 *struct{} `json:"CVE-2026-28928,omitempty"`
				Cve202628929 *struct{} `json:"CVE-2026-28929,omitempty"`
				Cve202628930 *struct{} `json:"CVE-2026-28930,omitempty"`
				Cve202628931 *struct{} `json:"CVE-2026-28931,omitempty"`
				Cve202628932 *struct{} `json:"CVE-2026-28932,omitempty"`
				Cve202628933 *struct{} `json:"CVE-2026-28933,omitempty"`
				Cve202628934 *struct{} `json:"CVE-2026-28934,omitempty"`
				Cve202628935 *struct{} `json:"CVE-2026-28935,omitempty"`
				Cve202628936 *struct{} `json:"CVE-2026-28936,omitempty"`
				Cve202628937 *struct{} `json:"CVE-2026-28937,omitempty"`
				Cve202628940 *struct{} `json:"CVE-2026-28940,omitempty"`
				Cve202628941 *struct{} `json:"CVE-2026-28941,omitempty"`
				Cve202628942 *struct{} `json:"CVE-2026-28942,omitempty"`
				Cve202628943 *struct{} `json:"CVE-2026-28943,omitempty"`
				Cve202628944 *struct{} `json:"CVE-2026-28944,omitempty"`
				Cve202628945 *struct{} `json:"CVE-2026-28945,omitempty"`
				Cve202628946 *struct{} `json:"CVE-2026-28946,omitempty"`
				Cve202628947 *struct{} `json:"CVE-2026-28947,omitempty"`
				Cve202628951 *struct{} `json:"CVE-2026-28951,omitempty"`
				Cve202628952 *struct{} `json:"CVE-2026-28952,omitempty"`
				Cve202628953 *struct{} `json:"CVE-2026-28953,omitempty"`
				Cve202628954 *struct{} `json:"CVE-2026-28954,omitempty"`
				Cve202628955 *struct{} `json:"CVE-2026-28955,omitempty"`
				Cve202628956 *struct{} `json:"CVE-2026-28956,omitempty"`
				Cve202628958 *struct{} `json:"CVE-2026-28958,omitempty"`
				Cve202628959 *struct{} `json:"CVE-2026-28959,omitempty"`
				Cve202628961 *struct{} `json:"CVE-2026-28961,omitempty"`
				Cve202628962 *struct{} `json:"CVE-2026-28962,omitempty"`
				Cve202628966 *struct{} `json:"CVE-2026-28966,omitempty"`
				Cve202628968 *struct{} `json:"CVE-2026-28968,omitempty"`
				Cve202628969 *struct{} `json:"CVE-2026-28969,omitempty"`
				Cve202628971 *struct{} `json:"CVE-2026-28971,omitempty"`
				Cve202628972 *struct{} `json:"CVE-2026-28972,omitempty"`
				Cve202628973 *struct{} `json:"CVE-2026-28973,omitempty"`
				Cve202628974 *struct{} `json:"CVE-2026-28974,omitempty"`
				Cve202628976 *struct{} `json:"CVE-2026-28976,omitempty"`
				Cve202628977 *struct{} `json:"CVE-2026-28977,omitempty"`
				Cve202628978 *struct{} `json:"CVE-2026-28978,omitempty"`
				Cve202628979 *struct{} `json:"CVE-2026-28979,omitempty"`
				Cve202628981 *struct{} `json:"CVE-2026-28981,omitempty"`
				Cve202628982 *struct{} `json:"CVE-2026-28982,omitempty"`
				Cve202628983 *struct{} `json:"CVE-2026-28983,omitempty"`
				Cve202628984 *struct{} `json:"CVE-2026-28984,omitempty"`
				Cve202628985 *struct{} `json:"CVE-2026-28985,omitempty"`
				Cve202628986 *struct{} `json:"CVE-2026-28986,omitempty"`
				Cve202628987 *struct{} `json:"CVE-2026-28987,omitempty"`
				Cve202628988 *struct{} `json:"CVE-2026-28988,omitempty"`
				Cve202628990 *struct{} `json:"CVE-2026-28990,omitempty"`
				Cve202628991 *struct{} `json:"CVE-2026-28991,omitempty"`
				Cve202628992 *struct{} `json:"CVE-2026-28992,omitempty"`
				Cve202628993 *struct{} `json:"CVE-2026-28993,omitempty"`
				Cve202628994 *struct{} `json:"CVE-2026-28994,omitempty"`
				Cve202628995 *struct{} `json:"CVE-2026-28995,omitempty"`
				Cve202628996 *struct{} `json:"CVE-2026-28996,omitempty"`
				Cve202634979 *struct{} `json:"CVE-2026-34979,omitempty"`
				Cve20263783  *struct{} `json:"CVE-2026-3783,omitempty"`
				Cve20263784  *struct{} `json:"CVE-2026-3784,omitempty"`
				Cve202639868 *struct{} `json:"CVE-2026-39868,omitempty"`
				Cve202639869 *struct{} `json:"CVE-2026-39869,omitempty"`
				Cve202639870 *struct{} `json:"CVE-2026-39870,omitempty"`
				Cve202639871 *struct{} `json:"CVE-2026-39871,omitempty"`
				Cve202639872 *struct{} `json:"CVE-2026-39872,omitempty"`
				Cve202639873 *struct{} `json:"CVE-2026-39873,omitempty"`
				Cve202639874 *struct{} `json:"CVE-2026-39874,omitempty"`
				Cve202639875 *struct{} `json:"CVE-2026-39875,omitempty"`
				Cve202639877 *struct{} `json:"CVE-2026-39877,omitempty"`
				Cve202643652 *struct{} `json:"CVE-2026-43652,omitempty"`
				Cve202643653 *struct{} `json:"CVE-2026-43653,omitempty"`
				Cve202643654 *struct{} `json:"CVE-2026-43654,omitempty"`
				Cve202643655 *struct{} `json:"CVE-2026-43655,omitempty"`
				Cve202643656 *struct{} `json:"CVE-2026-43656,omitempty"`
				Cve202643658 *struct{} `json:"CVE-2026-43658,omitempty"`
				Cve202643659 *struct{} `json:"CVE-2026-43659,omitempty"`
				Cve202643660 *struct{} `json:"CVE-2026-43660,omitempty"`
				Cve202643661 *struct{} `json:"CVE-2026-43661,omitempty"`
				Cve202643663 *struct{} `json:"CVE-2026-43663,omitempty"`
				Cve202643664 *struct{} `json:"CVE-2026-43664,omitempty"`
				Cve202643665 *struct{} `json:"CVE-2026-43665,omitempty"`
				Cve202643666 *struct{} `json:"CVE-2026-43666,omitempty"`
				Cve202643667 *struct{} `json:"CVE-2026-43667,omitempty"`
				Cve202643668 *struct{} `json:"CVE-2026-43668,omitempty"`
				Cve202643670 *struct{} `json:"CVE-2026-43670,omitempty"`
				Cve202643672 *struct{} `json:"CVE-2026-43672,omitempty"`
				Cve202643673 *struct{} `json:"CVE-2026-43673,omitempty"`
				Cve202643676 *struct{} `json:"CVE-2026-43676,omitempty"`
				Cve202643677 *struct{} `json:"CVE-2026-43677,omitempty"`
				Cve202643681 *struct{} `json:"CVE-2026-43681,omitempty"`
				Cve202643682 *struct{} `json:"CVE-2026-43682,omitempty"`
				Cve202643683 *struct{} `json:"CVE-2026-43683,omitempty"`
				Cve202643684 *struct{} `json:"CVE-2026-43684,omitempty"`
				Cve202643686 *struct{} `json:"CVE-2026-43686,omitempty"`
				Cve202643687 *struct{} `json:"CVE-2026-43687,omitempty"`
				Cve202643688 *struct{} `json:"CVE-2026-43688,omitempty"`
				Cve202643689 *struct{} `json:"CVE-2026-43689,omitempty"`
				Cve202643690 *struct{} `json:"CVE-2026-43690,omitempty"`
				Cve202643691 *struct{} `json:"CVE-2026-43691,omitempty"`
				Cve202643692 *struct{} `json:"CVE-2026-43692,omitempty"`
				Cve202643693 *struct{} `json:"CVE-2026-43693,omitempty"`
				Cve202643694 *struct{} `json:"CVE-2026-43694,omitempty"`
				Cve202643695 *struct{} `json:"CVE-2026-43695,omitempty"`
				Cve202643696 *struct{} `json:"CVE-2026-43696,omitempty"`
				Cve202643697 *struct{} `json:"CVE-2026-43697,omitempty"`
				Cve202643698 *struct{} `json:"CVE-2026-43698,omitempty"`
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
				Cve202643710 *struct{} `json:"CVE-2026-43710,omitempty"`
				Cve202643711 *struct{} `json:"CVE-2026-43711,omitempty"`
				Cve202643712 *struct{} `json:"CVE-2026-43712,omitempty"`
				Cve202643713 *struct{} `json:"CVE-2026-43713,omitempty"`
				Cve202643714 *struct{} `json:"CVE-2026-43714,omitempty"`
				Cve202643715 *struct{} `json:"CVE-2026-43715,omitempty"`
				Cve202643716 *struct{} `json:"CVE-2026-43716,omitempty"`
				Cve202643717 *struct{} `json:"CVE-2026-43717,omitempty"`
				Cve202643718 *struct{} `json:"CVE-2026-43718,omitempty"`
				Cve202643719 *struct{} `json:"CVE-2026-43719,omitempty"`
				Cve202643720 *struct{} `json:"CVE-2026-43720,omitempty"`
				Cve202643721 *struct{} `json:"CVE-2026-43721,omitempty"`
				Cve202643722 *struct{} `json:"CVE-2026-43722,omitempty"`
				Cve202643723 *struct{} `json:"CVE-2026-43723,omitempty"`
				Cve202643724 *struct{} `json:"CVE-2026-43724,omitempty"`
				Cve202643725 *struct{} `json:"CVE-2026-43725,omitempty"`
				Cve202643726 *struct{} `json:"CVE-2026-43726,omitempty"`
				Cve202643727 *struct{} `json:"CVE-2026-43727,omitempty"`
				Cve202643728 *struct{} `json:"CVE-2026-43728,omitempty"`
				Cve202643729 *struct{} `json:"CVE-2026-43729,omitempty"`
				Cve202643730 *struct{} `json:"CVE-2026-43730,omitempty"`
				Cve202643731 *struct{} `json:"CVE-2026-43731,omitempty"`
				Cve202643732 *struct{} `json:"CVE-2026-43732,omitempty"`
				Cve202643733 *struct{} `json:"CVE-2026-43733,omitempty"`
				Cve202643734 *struct{} `json:"CVE-2026-43734,omitempty"`
				Cve202643735 *struct{} `json:"CVE-2026-43735,omitempty"`
				Cve202643736 *struct{} `json:"CVE-2026-43736,omitempty"`
				Cve202643737 *struct{} `json:"CVE-2026-43737,omitempty"`
				Cve202643738 *struct{} `json:"CVE-2026-43738,omitempty"`
				Cve202643739 *struct{} `json:"CVE-2026-43739,omitempty"`
				Cve202643740 *struct{} `json:"CVE-2026-43740,omitempty"`
				Cve202643741 *struct{} `json:"CVE-2026-43741,omitempty"`
				Cve202643742 *struct{} `json:"CVE-2026-43742,omitempty"`
				Cve202643743 *struct{} `json:"CVE-2026-43743,omitempty"`
				Cve202643744 *struct{} `json:"CVE-2026-43744,omitempty"`
				Cve202643745 *struct{} `json:"CVE-2026-43745,omitempty"`
				Cve202643746 *struct{} `json:"CVE-2026-43746,omitempty"`
				Cve202643747 *struct{} `json:"CVE-2026-43747,omitempty"`
				Cve202643748 *struct{} `json:"CVE-2026-43748,omitempty"`
				Cve202643749 *struct{} `json:"CVE-2026-43749,omitempty"`
				Cve202643750 *struct{} `json:"CVE-2026-43750,omitempty"`
				Cve202643753 *struct{} `json:"CVE-2026-43753,omitempty"`
				Cve202643754 *struct{} `json:"CVE-2026-43754,omitempty"`
				Cve202643755 *struct{} `json:"CVE-2026-43755,omitempty"`
				Cve202643756 *struct{} `json:"CVE-2026-43756,omitempty"`
				Cve202643757 *struct{} `json:"CVE-2026-43757,omitempty"`
				Cve202643758 *struct{} `json:"CVE-2026-43758,omitempty"`
				Cve202643759 *struct{} `json:"CVE-2026-43759,omitempty"`
				Cve202643760 *struct{} `json:"CVE-2026-43760,omitempty"`
				Cve202643761 *struct{} `json:"CVE-2026-43761,omitempty"`
				Cve202643762 *struct{} `json:"CVE-2026-43762,omitempty"`
				Cve202643763 *struct{} `json:"CVE-2026-43763,omitempty"`
				Cve202643764 *struct{} `json:"CVE-2026-43764,omitempty"`
				Cve202643765 *struct{} `json:"CVE-2026-43765,omitempty"`
				Cve202643766 *struct{} `json:"CVE-2026-43766,omitempty"`
				Cve202643767 *struct{} `json:"CVE-2026-43767,omitempty"`
				Cve202643768 *struct{} `json:"CVE-2026-43768,omitempty"`
				Cve202643769 *struct{} `json:"CVE-2026-43769,omitempty"`
				Cve202643770 *struct{} `json:"CVE-2026-43770,omitempty"`
				Cve202643771 *struct{} `json:"CVE-2026-43771,omitempty"`
				Cve202643772 *struct{} `json:"CVE-2026-43772,omitempty"`
				Cve202643773 *struct{} `json:"CVE-2026-43773,omitempty"`
				Cve202643774 *struct{} `json:"CVE-2026-43774,omitempty"`
				Cve202643775 *struct{} `json:"CVE-2026-43775,omitempty"`
				Cve202643776 *struct{} `json:"CVE-2026-43776,omitempty"`
				Cve202643777 *struct{} `json:"CVE-2026-43777,omitempty"`
				Cve202643778 *struct{} `json:"CVE-2026-43778,omitempty"`
				Cve202643779 *struct{} `json:"CVE-2026-43779,omitempty"`
				Cve202643780 *struct{} `json:"CVE-2026-43780,omitempty"`
				Cve202643781 *struct{} `json:"CVE-2026-43781,omitempty"`
				Cve202643782 *struct{} `json:"CVE-2026-43782,omitempty"`
				Cve202643783 *struct{} `json:"CVE-2026-43783,omitempty"`
				Cve202643785 *struct{} `json:"CVE-2026-43785,omitempty"`
				Cve202643786 *struct{} `json:"CVE-2026-43786,omitempty"`
				Cve202643787 *struct{} `json:"CVE-2026-43787,omitempty"`
				Cve202643788 *struct{} `json:"CVE-2026-43788,omitempty"`
				Cve202643789 *struct{} `json:"CVE-2026-43789,omitempty"`
				Cve202643790 *struct{} `json:"CVE-2026-43790,omitempty"`
				Cve202643791 *struct{} `json:"CVE-2026-43791,omitempty"`
				Cve202643792 *struct{} `json:"CVE-2026-43792,omitempty"`
				Cve202643793 *struct{} `json:"CVE-2026-43793,omitempty"`
				Cve202643794 *struct{} `json:"CVE-2026-43794,omitempty"`
				Cve202643795 *struct{} `json:"CVE-2026-43795,omitempty"`
				Cve202643796 *struct{} `json:"CVE-2026-43796,omitempty"`
				Cve202643797 *struct{} `json:"CVE-2026-43797,omitempty"`
				Cve202643799 *struct{} `json:"CVE-2026-43799,omitempty"`
				Cve202643800 *struct{} `json:"CVE-2026-43800,omitempty"`
				Cve202643801 *struct{} `json:"CVE-2026-43801,omitempty"`
				Cve202643802 *struct{} `json:"CVE-2026-43802,omitempty"`
				Cve202643803 *struct{} `json:"CVE-2026-43803,omitempty"`
				Cve202643804 *struct{} `json:"CVE-2026-43804,omitempty"`
				Cve202643805 *struct{} `json:"CVE-2026-43805,omitempty"`
				Cve202643806 *struct{} `json:"CVE-2026-43806,omitempty"`
				Cve202643807 *struct{} `json:"CVE-2026-43807,omitempty"`
				Cve202643808 *struct{} `json:"CVE-2026-43808,omitempty"`
				Cve202643809 *struct{} `json:"CVE-2026-43809,omitempty"`
				Cve202643810 *struct{} `json:"CVE-2026-43810,omitempty"`
				Cve202643812 *struct{} `json:"CVE-2026-43812,omitempty"`
				Cve202643813 *struct{} `json:"CVE-2026-43813,omitempty"`
				Cve202643814 *struct{} `json:"CVE-2026-43814,omitempty"`
				Cve202643815 *struct{} `json:"CVE-2026-43815,omitempty"`
				Cve202643816 *struct{} `json:"CVE-2026-43816,omitempty"`
				Cve202643817 *struct{} `json:"CVE-2026-43817,omitempty"`
				Cve202643818 *struct{} `json:"CVE-2026-43818,omitempty"`
				Cve202643819 *struct{} `json:"CVE-2026-43819,omitempty"`
				Cve202643821 *struct{} `json:"CVE-2026-43821,omitempty"`
				Cve202643822 *struct{} `json:"CVE-2026-43822,omitempty"`
				Cve20264424  *struct{} `json:"CVE-2026-4424,omitempty"`
				Cve202664691 *struct{} `json:"CVE-2026-64691,omitempty"`
				Cve202664692 *struct{} `json:"CVE-2026-64692,omitempty"`
				Cve202664693 *struct{} `json:"CVE-2026-64693,omitempty"`
				Cve202664694 *struct{} `json:"CVE-2026-64694,omitempty"`
				Cve202664695 *struct{} `json:"CVE-2026-64695,omitempty"`
				Cve202664696 *struct{} `json:"CVE-2026-64696,omitempty"`
				Cve202664697 *struct{} `json:"CVE-2026-64697,omitempty"`
				Cve202664698 *struct{} `json:"CVE-2026-64698,omitempty"`
				Cve202664699 *struct{} `json:"CVE-2026-64699,omitempty"`
				Cve202664700 *struct{} `json:"CVE-2026-64700,omitempty"`
				Cve202664701 *struct{} `json:"CVE-2026-64701,omitempty"`
				Cve202664702 *struct{} `json:"CVE-2026-64702,omitempty"`
				Cve202664703 *struct{} `json:"CVE-2026-64703,omitempty"`
				Cve202664704 *struct{} `json:"CVE-2026-64704,omitempty"`
				Cve202664705 *struct{} `json:"CVE-2026-64705,omitempty"`
				Cve202664706 *struct{} `json:"CVE-2026-64706,omitempty"`
				Cve202664707 *struct{} `json:"CVE-2026-64707,omitempty"`
				Cve202664708 *struct{} `json:"CVE-2026-64708,omitempty"`
				Cve202664709 *struct{} `json:"CVE-2026-64709,omitempty"`
				Cve202664710 *struct{} `json:"CVE-2026-64710,omitempty"`
				Cve202664711 *struct{} `json:"CVE-2026-64711,omitempty"`
				Cve202664712 *struct{} `json:"CVE-2026-64712,omitempty"`
				Cve202664713 *struct{} `json:"CVE-2026-64713,omitempty"`
				Cve202664714 *struct{} `json:"CVE-2026-64714,omitempty"`
				Cve202664715 *struct{} `json:"CVE-2026-64715,omitempty"`
				Cve202664716 *struct{} `json:"CVE-2026-64716,omitempty"`
				Cve202664717 *struct{} `json:"CVE-2026-64717,omitempty"`
				Cve202664718 *struct{} `json:"CVE-2026-64718,omitempty"`
				Cve202664719 *struct{} `json:"CVE-2026-64719,omitempty"`
				Cve202664720 *struct{} `json:"CVE-2026-64720,omitempty"`
				Cve202664721 *struct{} `json:"CVE-2026-64721,omitempty"`
				Cve202664722 *struct{} `json:"CVE-2026-64722,omitempty"`
				Cve202664723 *struct{} `json:"CVE-2026-64723,omitempty"`
				Cve202664724 *struct{} `json:"CVE-2026-64724,omitempty"`
				Cve202664725 *struct{} `json:"CVE-2026-64725,omitempty"`
				Cve202664726 *struct{} `json:"CVE-2026-64726,omitempty"`
				Cve202664727 *struct{} `json:"CVE-2026-64727,omitempty"`
				Cve202664728 *struct{} `json:"CVE-2026-64728,omitempty"`
				Cve202664729 *struct{} `json:"CVE-2026-64729,omitempty"`
				Cve202664730 *struct{} `json:"CVE-2026-64730,omitempty"`
				Cve202664731 *struct{} `json:"CVE-2026-64731,omitempty"`
				Cve202664732 *struct{} `json:"CVE-2026-64732,omitempty"`
				Cve202664733 *struct{} `json:"CVE-2026-64733,omitempty"`
				Cve202664734 *struct{} `json:"CVE-2026-64734,omitempty"`
				Cve202664735 *struct{} `json:"CVE-2026-64735,omitempty"`
				Cve202664736 *struct{} `json:"CVE-2026-64736,omitempty"`
				Cve202664737 *struct{} `json:"CVE-2026-64737,omitempty"`
				Cve202664738 *struct{} `json:"CVE-2026-64738,omitempty"`
				Cve202664739 *struct{} `json:"CVE-2026-64739,omitempty"`
				Cve202664740 *struct{} `json:"CVE-2026-64740,omitempty"`
				Cve202664743 *struct{} `json:"CVE-2026-64743,omitempty"`
				Cve202664744 *struct{} `json:"CVE-2026-64744,omitempty"`
				Cve202664745 *struct{} `json:"CVE-2026-64745,omitempty"`
				Cve202664746 *struct{} `json:"CVE-2026-64746,omitempty"`
				Cve202664747 *struct{} `json:"CVE-2026-64747,omitempty"`
				Cve202664749 *struct{} `json:"CVE-2026-64749,omitempty"`
				Cve202664750 *struct{} `json:"CVE-2026-64750,omitempty"`
				Cve202664751 *struct{} `json:"CVE-2026-64751,omitempty"`
				Cve202664752 *struct{} `json:"CVE-2026-64752,omitempty"`
				Cve202664753 *struct{} `json:"CVE-2026-64753,omitempty"`
				Cve202664754 *struct{} `json:"CVE-2026-64754,omitempty"`
				Cve202664756 *struct{} `json:"CVE-2026-64756,omitempty"`
				Cve202664757 *struct{} `json:"CVE-2026-64757,omitempty"`
				Cve202664758 *struct{} `json:"CVE-2026-64758,omitempty"`
				Cve202664759 *struct{} `json:"CVE-2026-64759,omitempty"`
				Cve202664760 *struct{} `json:"CVE-2026-64760,omitempty"`
				Cve202664762 *struct{} `json:"CVE-2026-64762,omitempty"`
				Cve202664763 *struct{} `json:"CVE-2026-64763,omitempty"`
				Cve202664764 *struct{} `json:"CVE-2026-64764,omitempty"`
				Cve202664765 *struct{} `json:"CVE-2026-64765,omitempty"`
				Cve202664766 *struct{} `json:"CVE-2026-64766,omitempty"`
				Cve202664767 *struct{} `json:"CVE-2026-64767,omitempty"`
				Cve202664768 *struct{} `json:"CVE-2026-64768,omitempty"`
				Cve202664769 *struct{} `json:"CVE-2026-64769,omitempty"`
				Cve202664770 *struct{} `json:"CVE-2026-64770,omitempty"`
				Cve202664771 *struct{} `json:"CVE-2026-64771,omitempty"`
				Cve202664772 *struct{} `json:"CVE-2026-64772,omitempty"`
				Cve202664774 *struct{} `json:"CVE-2026-64774,omitempty"`
				Cve202664775 *struct{} `json:"CVE-2026-64775,omitempty"`
				Cve202664776 *struct{} `json:"CVE-2026-64776,omitempty"`
				Cve202664778 *struct{} `json:"CVE-2026-64778,omitempty"`
				Cve202664779 *struct{} `json:"CVE-2026-64779,omitempty"`
				Cve202664780 *struct{} `json:"CVE-2026-64780,omitempty"`
				Cve202664781 *struct{} `json:"CVE-2026-64781,omitempty"`
				Cve202664782 *struct{} `json:"CVE-2026-64782,omitempty"`
				Cve202664783 *struct{} `json:"CVE-2026-64783,omitempty"`
				Cve202664784 *struct{} `json:"CVE-2026-64784,omitempty"`
				Cve202664787 *struct{} `json:"CVE-2026-64787,omitempty"`
				Cve202664788 *struct{} `json:"CVE-2026-64788,omitempty"`
				Cve202664789 *struct{} `json:"CVE-2026-64789,omitempty"`
				Cve202664790 *struct{} `json:"CVE-2026-64790,omitempty"`
				Cve202665327 *struct{} `json:"CVE-2026-65327,omitempty"`
				Cve202665330 *struct{} `json:"CVE-2026-65330,omitempty"`
				Cve202665331 *struct{} `json:"CVE-2026-65331,omitempty"`
				Cve202665332 *struct{} `json:"CVE-2026-65332,omitempty"`
				Cve202665333 *struct{} `json:"CVE-2026-65333,omitempty"`
				Cve202665334 *struct{} `json:"CVE-2026-65334,omitempty"`
				Cve202665335 *struct{} `json:"CVE-2026-65335,omitempty"`
				Cve202665336 *struct{} `json:"CVE-2026-65336,omitempty"`
				Cve202665337 *struct{} `json:"CVE-2026-65337,omitempty"`
				Cve202665338 *struct{} `json:"CVE-2026-65338,omitempty"`
				Cve202665339 *struct{} `json:"CVE-2026-65339,omitempty"`
				Cve202665340 *struct{} `json:"CVE-2026-65340,omitempty"`
				Cve202665341 *struct{} `json:"CVE-2026-65341,omitempty"`
				Cve202665342 *struct{} `json:"CVE-2026-65342,omitempty"`
				Cve202665343 *struct{} `json:"CVE-2026-65343,omitempty"`
				Cve202665344 *struct{} `json:"CVE-2026-65344,omitempty"`
				Cve202665345 *struct{} `json:"CVE-2026-65345,omitempty"`
				Cve202665346 *struct{} `json:"CVE-2026-65346,omitempty"`
				Cve202665347 *struct{} `json:"CVE-2026-65347,omitempty"`
				Cve202665348 *struct{} `json:"CVE-2026-65348,omitempty"`
				Cve202665349 *struct{} `json:"CVE-2026-65349,omitempty"`
				Cve202665350 *struct{} `json:"CVE-2026-65350,omitempty"`
				Cve202665351 *struct{} `json:"CVE-2026-65351,omitempty"`
				Cve202665352 *struct{} `json:"CVE-2026-65352,omitempty"`
				Cve202665353 *struct{} `json:"CVE-2026-65353,omitempty"`
				Cve202665354 *struct{} `json:"CVE-2026-65354,omitempty"`
				Cve202665355 *struct{} `json:"CVE-2026-65355,omitempty"`
				Cve202665356 *struct{} `json:"CVE-2026-65356,omitempty"`
				Cve202665357 *struct{} `json:"CVE-2026-65357,omitempty"`
				Cve202665358 *struct{} `json:"CVE-2026-65358,omitempty"`
				Cve202665359 *struct{} `json:"CVE-2026-65359,omitempty"`
				Cve202665360 *struct{} `json:"CVE-2026-65360,omitempty"`
				Cve202665361 *struct{} `json:"CVE-2026-65361,omitempty"`
				Cve202665362 *struct{} `json:"CVE-2026-65362,omitempty"`
				Cve202665363 *struct{} `json:"CVE-2026-65363,omitempty"`
				Cve202665364 *struct{} `json:"CVE-2026-65364,omitempty"`
				Cve202665365 *struct{} `json:"CVE-2026-65365,omitempty"`
				Cve202665368 *struct{} `json:"CVE-2026-65368,omitempty"`
				Cve202665369 *struct{} `json:"CVE-2026-65369,omitempty"`
				Cve202665371 *struct{} `json:"CVE-2026-65371,omitempty"`
				Cve202665372 *struct{} `json:"CVE-2026-65372,omitempty"`
				Cve202665373 *struct{} `json:"CVE-2026-65373,omitempty"`
				Cve202665374 *struct{} `json:"CVE-2026-65374,omitempty"`
				Cve202665375 *struct{} `json:"CVE-2026-65375,omitempty"`
				Cve202665376 *struct{} `json:"CVE-2026-65376,omitempty"`
				Cve202665377 *struct{} `json:"CVE-2026-65377,omitempty"`
				Cve202665378 *struct{} `json:"CVE-2026-65378,omitempty"`
				Cve202665379 *struct{} `json:"CVE-2026-65379,omitempty"`
				Cve202665380 *struct{} `json:"CVE-2026-65380,omitempty"`
				Cve202665381 *struct{} `json:"CVE-2026-65381,omitempty"`
				Cve202665382 *struct{} `json:"CVE-2026-65382,omitempty"`
				Cve202665383 *struct{} `json:"CVE-2026-65383,omitempty"`
				Cve202665384 *struct{} `json:"CVE-2026-65384,omitempty"`
				Cve202665386 *struct{} `json:"CVE-2026-65386,omitempty"`
				Cve202665387 *struct{} `json:"CVE-2026-65387,omitempty"`
				Cve202665390 *struct{} `json:"CVE-2026-65390,omitempty"`
				Cve202665391 *struct{} `json:"CVE-2026-65391,omitempty"`
				Cve202665392 *struct{} `json:"CVE-2026-65392,omitempty"`
				Cve202665393 *struct{} `json:"CVE-2026-65393,omitempty"`
				Cve202665394 *struct{} `json:"CVE-2026-65394,omitempty"`
				Cve202665395 *struct{} `json:"CVE-2026-65395,omitempty"`
				Cve202665396 *struct{} `json:"CVE-2026-65396,omitempty"`
				Cve202665397 *struct{} `json:"CVE-2026-65397,omitempty"`
				Cve202665398 *struct{} `json:"CVE-2026-65398,omitempty"`
				Cve202665399 *struct{} `json:"CVE-2026-65399,omitempty"`
				Cve202665400 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2026-65400,omitempty"`
				Cve202665401 *struct{} `json:"CVE-2026-65401,omitempty"`
				Cve202665402 *struct{} `json:"CVE-2026-65402,omitempty"`
				Cve202665403 *struct{} `json:"CVE-2026-65403,omitempty"`
				Cve202665404 *struct{} `json:"CVE-2026-65404,omitempty"`
				Cve202665405 *struct{} `json:"CVE-2026-65405,omitempty"`
				Cve202665406 *struct{} `json:"CVE-2026-65406,omitempty"`
				Cve202665407 *struct{} `json:"CVE-2026-65407,omitempty"`
				Cve202665408 *struct{} `json:"CVE-2026-65408,omitempty"`
				Cve202665409 *struct{} `json:"CVE-2026-65409,omitempty"`
				Cve202665410 *struct{} `json:"CVE-2026-65410,omitempty"`
				Cve202665412 *struct{} `json:"CVE-2026-65412,omitempty"`
				Cve202665413 *struct{} `json:"CVE-2026-65413,omitempty"`
				Cve202665414 *struct{} `json:"CVE-2026-65414,omitempty"`
				Cve202665415 *struct{} `json:"CVE-2026-65415,omitempty"`
				Cve202684487 *struct{} `json:"CVE-2026-84487,omitempty"`
				Cve202684489 *struct{} `json:"CVE-2026-84489,omitempty"`
				Cve202684491 *struct{} `json:"CVE-2026-84491,omitempty"`
				Cve202684492 *struct{} `json:"CVE-2026-84492,omitempty"`
				Cve202684494 *struct{} `json:"CVE-2026-84494,omitempty"`
				Cve202684495 *struct{} `json:"CVE-2026-84495,omitempty"`
				Cve202684496 *struct{} `json:"CVE-2026-84496,omitempty"`
				Cve202684497 *struct{} `json:"CVE-2026-84497,omitempty"`
				Cve202684498 *struct{} `json:"CVE-2026-84498,omitempty"`
				Cve202684505 *struct{} `json:"CVE-2026-84505,omitempty"`
				Cve202684506 *struct{} `json:"CVE-2026-84506,omitempty"`
				Cve202684507 *struct{} `json:"CVE-2026-84507,omitempty"`
				Cve202684508 *struct{} `json:"CVE-2026-84508,omitempty"`
				Cve202684509 *struct{} `json:"CVE-2026-84509,omitempty"`
				Cve202684510 *struct{} `json:"CVE-2026-84510,omitempty"`
				Cve202684511 *struct{} `json:"CVE-2026-84511,omitempty"`
				Cve202684512 *struct{} `json:"CVE-2026-84512,omitempty"`
				Cve202684513 *struct{} `json:"CVE-2026-84513,omitempty"`
				Cve202684514 *struct{} `json:"CVE-2026-84514,omitempty"`
				Cve202684515 *struct{} `json:"CVE-2026-84515,omitempty"`
				Cve202684516 *struct{} `json:"CVE-2026-84516,omitempty"`
				Cve202684517 *struct{} `json:"CVE-2026-84517,omitempty"`
				Cve202684518 *struct{} `json:"CVE-2026-84518,omitempty"`
				Cve202684519 *struct{} `json:"CVE-2026-84519,omitempty"`
				Cve202684520 *struct{} `json:"CVE-2026-84520,omitempty"`
				Cve202684521 *struct{} `json:"CVE-2026-84521,omitempty"`
				Cve202684522 *struct{} `json:"CVE-2026-84522,omitempty"`
				Cve202684523 *struct{} `json:"CVE-2026-84523,omitempty"`
				Cve202684524 *struct{} `json:"CVE-2026-84524,omitempty"`
				Cve202684525 *struct{} `json:"CVE-2026-84525,omitempty"`
				Cve202684526 *struct{} `json:"CVE-2026-84526,omitempty"`
				Cve202684527 *struct{} `json:"CVE-2026-84527,omitempty"`
				Cve202684528 *struct{} `json:"CVE-2026-84528,omitempty"`
				Cve202684530 *struct{} `json:"CVE-2026-84530,omitempty"`
				Cve202684531 *struct{} `json:"CVE-2026-84531,omitempty"`
				Cve202684532 *struct{} `json:"CVE-2026-84532,omitempty"`
				Cve202684533 *struct{} `json:"CVE-2026-84533,omitempty"`
				Cve202684534 *struct{} `json:"CVE-2026-84534,omitempty"`
				Cve202684535 *struct{} `json:"CVE-2026-84535,omitempty"`
				Cve202684536 *struct{} `json:"CVE-2026-84536,omitempty"`
				Cve202684537 *struct{} `json:"CVE-2026-84537,omitempty"`
				Cve202684538 *struct{} `json:"CVE-2026-84538,omitempty"`
				Cve202684539 *struct{} `json:"CVE-2026-84539,omitempty"`
				Cve202684540 *struct{} `json:"CVE-2026-84540,omitempty"`
				Cve202684541 *struct{} `json:"CVE-2026-84541,omitempty"`
				Cve202684542 *struct{} `json:"CVE-2026-84542,omitempty"`
				Cve202684543 *struct{} `json:"CVE-2026-84543,omitempty"`
				Cve202684544 *struct{} `json:"CVE-2026-84544,omitempty"`
				Cve202684545 *struct{} `json:"CVE-2026-84545,omitempty"`
				Cve202684546 *struct{} `json:"CVE-2026-84546,omitempty"`
				Cve202684547 *struct{} `json:"CVE-2026-84547,omitempty"`
				Cve202684548 *struct{} `json:"CVE-2026-84548,omitempty"`
				Cve202684549 *struct{} `json:"CVE-2026-84549,omitempty"`
				Cve202684550 *struct{} `json:"CVE-2026-84550,omitempty"`
				Cve202684551 *struct{} `json:"CVE-2026-84551,omitempty"`
				Cve202684552 *struct{} `json:"CVE-2026-84552,omitempty"`
				Cve202684553 *struct{} `json:"CVE-2026-84553,omitempty"`
				Cve202684554 *struct{} `json:"CVE-2026-84554,omitempty"`
				Cve202684555 *struct{} `json:"CVE-2026-84555,omitempty"`
				Cve202684556 *struct{} `json:"CVE-2026-84556,omitempty"`
				Cve202684557 *struct{} `json:"CVE-2026-84557,omitempty"`
				Cve202684558 *struct{} `json:"CVE-2026-84558,omitempty"`
				Cve202684559 *struct{} `json:"CVE-2026-84559,omitempty"`
				Cve202684560 *struct{} `json:"CVE-2026-84560,omitempty"`
				Cve202684561 *struct{} `json:"CVE-2026-84561,omitempty"`
				Cve202684562 *struct{} `json:"CVE-2026-84562,omitempty"`
				Cve202684563 *struct{} `json:"CVE-2026-84563,omitempty"`
				Cve202684564 *struct{} `json:"CVE-2026-84564,omitempty"`
				Cve202684565 *struct{} `json:"CVE-2026-84565,omitempty"`
				Cve202684566 *struct{} `json:"CVE-2026-84566,omitempty"`
				Cve202684567 *struct{} `json:"CVE-2026-84567,omitempty"`
				Cve202684568 *struct{} `json:"CVE-2026-84568,omitempty"`
				Cve202684569 *struct{} `json:"CVE-2026-84569,omitempty"`
				Cve202684570 *struct{} `json:"CVE-2026-84570,omitempty"`
				Cve202684571 *struct{} `json:"CVE-2026-84571,omitempty"`
				Cve202684572 *struct{} `json:"CVE-2026-84572,omitempty"`
				Cve202684573 *struct{} `json:"CVE-2026-84573,omitempty"`
				Cve202684574 *struct{} `json:"CVE-2026-84574,omitempty"`
				Cve202684575 *struct{} `json:"CVE-2026-84575,omitempty"`
				Cve202684576 *struct{} `json:"CVE-2026-84576,omitempty"`
				Cve202684577 *struct{} `json:"CVE-2026-84577,omitempty"`
				Cve202684578 *struct{} `json:"CVE-2026-84578,omitempty"`
				Cve202684579 *struct{} `json:"CVE-2026-84579,omitempty"`
				Cve202684580 *struct{} `json:"CVE-2026-84580,omitempty"`
				Cve202684581 *struct{} `json:"CVE-2026-84581,omitempty"`
				Cve202684582 *struct{} `json:"CVE-2026-84582,omitempty"`
				Cve202684583 *struct{} `json:"CVE-2026-84583,omitempty"`
				Cve202684584 *struct{} `json:"CVE-2026-84584,omitempty"`
				Cve202684585 *struct{} `json:"CVE-2026-84585,omitempty"`
				Cve202684586 *struct{} `json:"CVE-2026-84586,omitempty"`
				Cve202684587 *struct{} `json:"CVE-2026-84587,omitempty"`
				Cve202684588 *struct{} `json:"CVE-2026-84588,omitempty"`
				Cve202684589 *struct{} `json:"CVE-2026-84589,omitempty"`
				Cve202684590 *struct{} `json:"CVE-2026-84590,omitempty"`
				Cve202684595 *struct{} `json:"CVE-2026-84595,omitempty"`
				Cve202684596 *struct{} `json:"CVE-2026-84596,omitempty"`
				Cve202684597 *struct{} `json:"CVE-2026-84597,omitempty"`
				Cve202684599 *struct{} `json:"CVE-2026-84599,omitempty"`
				Cve202684600 *struct{} `json:"CVE-2026-84600,omitempty"`
				Cve202684601 *struct{} `json:"CVE-2026-84601,omitempty"`
				Cve202684602 *struct{} `json:"CVE-2026-84602,omitempty"`
				Cve202684604 *struct{} `json:"CVE-2026-84604,omitempty"`
				Cve202684606 *struct{} `json:"CVE-2026-84606,omitempty"`
				Cve202684607 *struct{} `json:"CVE-2026-84607,omitempty"`
				Cve202684608 *struct{} `json:"CVE-2026-84608,omitempty"`
				Cve202684609 *struct{} `json:"CVE-2026-84609,omitempty"`
				Cve202684610 *struct{} `json:"CVE-2026-84610,omitempty"`
				Cve202684611 *struct{} `json:"CVE-2026-84611,omitempty"`
				Cve202684612 *struct{} `json:"CVE-2026-84612,omitempty"`
				Cve202684613 *struct{} `json:"CVE-2026-84613,omitempty"`
				Cve202684616 *struct{} `json:"CVE-2026-84616,omitempty"`
				Cve202684617 *struct{} `json:"CVE-2026-84617,omitempty"`
				Cve202684618 *struct{} `json:"CVE-2026-84618,omitempty"`
				Cve202684619 *struct{} `json:"CVE-2026-84619,omitempty"`
				Cve202684620 *struct{} `json:"CVE-2026-84620,omitempty"`
				Cve202684621 *struct{} `json:"CVE-2026-84621,omitempty"`
				Cve202684622 *struct{} `json:"CVE-2026-84622,omitempty"`
				Cve202684624 *struct{} `json:"CVE-2026-84624,omitempty"`
				Cve202684625 *struct{} `json:"CVE-2026-84625,omitempty"`
				Cve202684626 *struct{} `json:"CVE-2026-84626,omitempty"`
				Cve202684627 *struct{} `json:"CVE-2026-84627,omitempty"`
				Cve202684628 *struct{} `json:"CVE-2026-84628,omitempty"`
				Cve202684630 *struct{} `json:"CVE-2026-84630,omitempty"`
				Cve202684631 *struct{} `json:"CVE-2026-84631,omitempty"`
				Cve202684632 *struct{} `json:"CVE-2026-84632,omitempty"`
				Cve202684633 *struct{} `json:"CVE-2026-84633,omitempty"`
				Cve202684634 *struct{} `json:"CVE-2026-84634,omitempty"`
				Cve202684635 *struct{} `json:"CVE-2026-84635,omitempty"`
				Cve202686868 *struct{} `json:"CVE-2026-86868,omitempty"`
				Cve202686869 *struct{} `json:"CVE-2026-86869,omitempty"`
				Cve202686870 *struct{} `json:"CVE-2026-86870,omitempty"`
				Cve202686871 *struct{} `json:"CVE-2026-86871,omitempty"`
				Cve202686876 *struct{} `json:"CVE-2026-86876,omitempty"`
				Cve202686877 *struct{} `json:"CVE-2026-86877,omitempty"`
				Cve202686881 *struct{} `json:"CVE-2026-86881,omitempty"`
				Cve202686882 *struct{} `json:"CVE-2026-86882,omitempty"`
				Cve202686884 *struct{} `json:"CVE-2026-86884,omitempty"`
				Cve202686888 *struct{} `json:"CVE-2026-86888,omitempty"`
				Cve202686889 *struct{} `json:"CVE-2026-86889,omitempty"`
				Cve202686891 *struct{} `json:"CVE-2026-86891,omitempty"`
				Cve202686894 *struct{} `json:"CVE-2026-86894,omitempty"`
				Cve202686896 *struct{} `json:"CVE-2026-86896,omitempty"`
				Cve202686897 *struct{} `json:"CVE-2026-86897,omitempty"`
				Cve202686898 *struct{} `json:"CVE-2026-86898,omitempty"`
				Cve202686900 *struct{} `json:"CVE-2026-86900,omitempty"`
				Cve202686901 *struct{} `json:"CVE-2026-86901,omitempty"`
				Cve202686902 *struct{} `json:"CVE-2026-86902,omitempty"`
				Cve202686903 *struct{} `json:"CVE-2026-86903,omitempty"`
				Cve202686905 *struct{} `json:"CVE-2026-86905,omitempty"`
				Cve202686907 *struct{} `json:"CVE-2026-86907,omitempty"`
				Cve202686909 *struct{} `json:"CVE-2026-86909,omitempty"`
				Cve202686910 *struct{} `json:"CVE-2026-86910,omitempty"`
				Cve202686911 *struct{} `json:"CVE-2026-86911,omitempty"`
				Cve202686913 *struct{} `json:"CVE-2026-86913,omitempty"`
				Cve202686914 *struct{} `json:"CVE-2026-86914,omitempty"`
				Cve202686915 *struct{} `json:"CVE-2026-86915,omitempty"`
				Cve202686916 *struct{} `json:"CVE-2026-86916,omitempty"`
				Cve202686917 *struct{} `json:"CVE-2026-86917,omitempty"`
				Cve202686918 *struct{} `json:"CVE-2026-86918,omitempty"`
				Cve202686919 *struct{} `json:"CVE-2026-86919,omitempty"`
				Cve202686920 *struct{} `json:"CVE-2026-86920,omitempty"`
				Cve202686921 *struct{} `json:"CVE-2026-86921,omitempty"`
				Cve202686922 *struct{} `json:"CVE-2026-86922,omitempty"`
				Cve202686923 *struct{} `json:"CVE-2026-86923,omitempty"`
				Cve202686924 *struct{} `json:"CVE-2026-86924,omitempty"`
				Cve202686925 *struct{} `json:"CVE-2026-86925,omitempty"`
				Cve202686928 *struct{} `json:"CVE-2026-86928,omitempty"`
				Cve202686929 *struct{} `json:"CVE-2026-86929,omitempty"`
				Cve202686931 *struct{} `json:"CVE-2026-86931,omitempty"`
				Cve202686932 *struct{} `json:"CVE-2026-86932,omitempty"`
				Cve202686933 *struct{} `json:"CVE-2026-86933,omitempty"`
				Cve202686935 *struct{} `json:"CVE-2026-86935,omitempty"`
				Cve202686936 *struct{} `json:"CVE-2026-86936,omitempty"`
				Cve202686937 *struct{} `json:"CVE-2026-86937,omitempty"`
				Cve202686939 *struct{} `json:"CVE-2026-86939,omitempty"`
				Cve202686940 *struct{} `json:"CVE-2026-86940,omitempty"`
				Cve202686941 *struct{} `json:"CVE-2026-86941,omitempty"`
				Cve202686942 *struct{} `json:"CVE-2026-86942,omitempty"`
				Cve202686943 *struct{} `json:"CVE-2026-86943,omitempty"`
				Cve202686944 *struct{} `json:"CVE-2026-86944,omitempty"`
				Cve202686945 *struct{} `json:"CVE-2026-86945,omitempty"`
				Cve202686946 *struct{} `json:"CVE-2026-86946,omitempty"`
				Cve202686950 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2026-86950,omitempty"`
				Cve202686953 *struct{} `json:"CVE-2026-86953,omitempty"`
				Cve202686954 *struct{} `json:"CVE-2026-86954,omitempty"`
				Cve202686957 *struct{} `json:"CVE-2026-86957,omitempty"`
				Cve202686958 *struct{} `json:"CVE-2026-86958,omitempty"`
				Cve202686959 *struct{} `json:"CVE-2026-86959,omitempty"`
				Cve202686961 *struct{} `json:"CVE-2026-86961,omitempty"`
				Cve202686962 *struct{} `json:"CVE-2026-86962,omitempty"`
				Cve202686964 *struct{} `json:"CVE-2026-86964,omitempty"`
				Cve202686966 *struct{} `json:"CVE-2026-86966,omitempty"`
				Cve202686968 *struct{} `json:"CVE-2026-86968,omitempty"`
				Cve202686969 *struct{} `json:"CVE-2026-86969,omitempty"`
				Cve202686970 *struct{} `json:"CVE-2026-86970,omitempty"`
				Cve202686971 *struct{} `json:"CVE-2026-86971,omitempty"`
				Cve202686972 *struct{} `json:"CVE-2026-86972,omitempty"`
				Cve202686973 *struct{} `json:"CVE-2026-86973,omitempty"`
				Cve202686974 *struct{} `json:"CVE-2026-86974,omitempty"`
				Cve202686975 *struct{} `json:"CVE-2026-86975,omitempty"`
				Cve202686976 *struct{} `json:"CVE-2026-86976,omitempty"`
				Cve202686978 *struct{} `json:"CVE-2026-86978,omitempty"`
				Cve202686979 *struct{} `json:"CVE-2026-86979,omitempty"`
				Cve202686980 *struct{} `json:"CVE-2026-86980,omitempty"`
				Cve202686981 *struct{} `json:"CVE-2026-86981,omitempty"`
				Cve202686982 *struct{} `json:"CVE-2026-86982,omitempty"`
				Cve202686984 *struct{} `json:"CVE-2026-86984,omitempty"`
				Cve202686985 *struct{} `json:"CVE-2026-86985,omitempty"`
				Cve202686986 *struct{} `json:"CVE-2026-86986,omitempty"`
				Cve202686988 *struct{} `json:"CVE-2026-86988,omitempty"`
				Cve202686990 *struct{} `json:"CVE-2026-86990,omitempty"`
				Cve202686991 *struct{} `json:"CVE-2026-86991,omitempty"`
				Cve202686992 *struct{} `json:"CVE-2026-86992,omitempty"`
			} `json:"CVEs"`
			DaysSincePreviousRelease int       `json:"DaysSincePreviousRelease,omitempty"`
			DeviceScope              string    `json:"DeviceScope"`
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
			SupportedDevices []string `json:"SupportedDevices,omitempty"`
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
		SupportedModels []struct {
			Identifiers struct {
				VmmX86_64 string `json:"VMM-x86_64,omitempty"`
				// "Mac13,1" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac13,2" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac14,10" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac14,12" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac14,13" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac14,14" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac14,15" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac14,2" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac14,3" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac14,5" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac14,6" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac14,7" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac14,8" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac14,9" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac15,10" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac15,11" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac15,12" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac15,13" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac15,14" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac15,3" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac15,4" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac15,5" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac15,6" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac15,7" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac15,8" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac15,9" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac16,1" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac16,10" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac16,11" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac16,12" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac16,13" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac16,2" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac16,3" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac16,5" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac16,6" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac16,7" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac16,8" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac16,9" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,10" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,11" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,12" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,13" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,14" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,15" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,16" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,2" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,3" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,4" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,5" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,6" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,7" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,8" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac17,9" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac18,1" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac18,2" cannot be unmarshalled into a struct field by encoding/json.
				// "Mac18,5" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBook10,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBook9,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookAir10,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookAir7,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookAir7,2" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookAir8,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookAir8,2" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookAir9,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro11,4" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro11,5" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro12,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro13,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro13,2" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro13,3" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro14,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro14,2" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro14,3" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro15,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro15,2" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro15,3" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro15,4" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro16,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro16,2" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro16,3" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro16,4" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro17,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro18,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro18,2" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro18,3" cannot be unmarshalled into a struct field by encoding/json.
				// "MacBookPro18,4" cannot be unmarshalled into a struct field by encoding/json.
				// "MacPro6,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacPro7,1" cannot be unmarshalled into a struct field by encoding/json.
				// "MacPro7,1-Rack" cannot be unmarshalled into a struct field by encoding/json.
				// "Macmini7,1" cannot be unmarshalled into a struct field by encoding/json.
				// "Macmini8,1" cannot be unmarshalled into a struct field by encoding/json.
				// "Macmini9,1" cannot be unmarshalled into a struct field by encoding/json.
				// "VirtualMac2,1" cannot be unmarshalled into a struct field by encoding/json.
				// "iMac16,1" cannot be unmarshalled into a struct field by encoding/json.
				// "iMac16,2" cannot be unmarshalled into a struct field by encoding/json.
				// "iMac17,1" cannot be unmarshalled into a struct field by encoding/json.
				// "iMac18,1" cannot be unmarshalled into a struct field by encoding/json.
				// "iMac18,2" cannot be unmarshalled into a struct field by encoding/json.
				// "iMac18,3" cannot be unmarshalled into a struct field by encoding/json.
				// "iMac19,1" cannot be unmarshalled into a struct field by encoding/json.
				// "iMac19,2" cannot be unmarshalled into a struct field by encoding/json.
				// "iMac20,1" cannot be unmarshalled into a struct field by encoding/json.
				// "iMac20,2" cannot be unmarshalled into a struct field by encoding/json.
				// "iMac21,1" cannot be unmarshalled into a struct field by encoding/json.
				// "iMac21,2" cannot be unmarshalled into a struct field by encoding/json.
				// "iMacPro1,1" cannot be unmarshalled into a struct field by encoding/json.
			} `json:"Identifiers"`
			Model string `json:"Model"`
			URL   string `json:"URL"`
		} `json:"SupportedModels"`
	} `json:"OSVersions"`
	ProductKeys struct {
		_26 struct {
			BackgroundSecurityImprovement []string `json:"BackgroundSecurityImprovement"`
			Update                        []string `json:"Update"`
			Upgrade                       []string `json:"Upgrade"`
		} `json:"26"`
		_27 struct {
			Update []string `json:"Update"`
		} `json:"27"`
	} `json:"ProductKeys"`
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
	UpdateHash       string `json:"UpdateHash"`
	Version          string `json:"Version"`
	XProtectPayloads struct {
		ReleaseDate                               time.Time `json:"ReleaseDate"`
		Com_Apple_XProtectFramework_XProtect      string    `json:"com.apple.XProtectFramework.XProtect"`
		Com_Apple_XprotectFramework_PluginService string    `json:"com.apple.XprotectFramework.PluginService"`
	} `json:"XProtectPayloads"`
	XProtectPlistConfigData struct {
		ReleaseDate        time.Time `json:"ReleaseDate"`
		Com_Apple_XProtect string    `json:"com.apple.XProtect"`
	} `json:"XProtectPlistConfigData"`
}
