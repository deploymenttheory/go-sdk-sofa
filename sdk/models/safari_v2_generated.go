package models

import (
	"time"
)

type SafariV2FeedResponse struct {
	AppVersions []struct {
		AppVersion string `json:"AppVersion"`
		Latest     struct {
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
			CvEs struct {
				Cve202524188 *struct{} `json:"CVE-2025-24188,omitempty"`
				Cve202531273 *struct{} `json:"CVE-2025-31273,omitempty"`
				Cve202531277 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2025-31277,omitempty"`
				Cve202531278 *struct{} `json:"CVE-2025-31278,omitempty"`
				Cve202543211 *struct{} `json:"CVE-2025-43211,omitempty"`
				Cve202543212 *struct{} `json:"CVE-2025-43212,omitempty"`
				Cve202543213 *struct{} `json:"CVE-2025-43213,omitempty"`
				Cve202543214 *struct{} `json:"CVE-2025-43214,omitempty"`
				Cve202543216 *struct{} `json:"CVE-2025-43216,omitempty"`
				Cve202543227 *struct{} `json:"CVE-2025-43227,omitempty"`
				Cve202543228 *struct{} `json:"CVE-2025-43228,omitempty"`
				Cve202543229 *struct{} `json:"CVE-2025-43229,omitempty"`
				Cve202543240 *struct{} `json:"CVE-2025-43240,omitempty"`
				Cve202543265 *struct{} `json:"CVE-2025-43265,omitempty"`
				Cve20256558  *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2025-6558,omitempty"`
				Cve20257424   *struct{} `json:"CVE-2025-7424,omitempty"`
				Cve20257425   *struct{} `json:"CVE-2025-7425,omitempty"`
				Cve2026125350 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2026-125350,omitempty"`
				Cve2026132361 *struct{} `json:"CVE-2026-132361,omitempty"`
				Cve2026132374 *struct{} `json:"CVE-2026-132374,omitempty"`
				Cve2026132406 *struct{} `json:"CVE-2026-132406,omitempty"`
				Cve2026132408 *struct{} `json:"CVE-2026-132408,omitempty"`
				Cve2026132411 *struct{} `json:"CVE-2026-132411,omitempty"`
				Cve2026132415 *struct{} `json:"CVE-2026-132415,omitempty"`
				Cve2026132452 *struct{} `json:"CVE-2026-132452,omitempty"`
				Cve2026132509 *struct{} `json:"CVE-2026-132509,omitempty"`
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
				Cve2026132525 *struct{} `json:"CVE-2026-132525,omitempty"`
				Cve2026132528 *struct{} `json:"CVE-2026-132528,omitempty"`
				Cve2026145377 *struct{} `json:"CVE-2026-145377,omitempty"`
				Cve2026145397 *struct{} `json:"CVE-2026-145397,omitempty"`
				Cve2026145404 *struct{} `json:"CVE-2026-145404,omitempty"`
				Cve2026145405 *struct{} `json:"CVE-2026-145405,omitempty"`
				Cve2026145406 *struct{} `json:"CVE-2026-145406,omitempty"`
				Cve2026145407 *struct{} `json:"CVE-2026-145407,omitempty"`
				Cve2026145409 *struct{} `json:"CVE-2026-145409,omitempty"`
				Cve2026145410 *struct{} `json:"CVE-2026-145410,omitempty"`
				Cve2026145416 *struct{} `json:"CVE-2026-145416,omitempty"`
				Cve2026145424 *struct{} `json:"CVE-2026-145424,omitempty"`
				Cve202643794  *struct{} `json:"CVE-2026-43794,omitempty"`
				Cve202643795  *struct{} `json:"CVE-2026-43795,omitempty"`
				Cve202664715  *struct{} `json:"CVE-2026-64715,omitempty"`
				Cve202664778  *struct{} `json:"CVE-2026-64778,omitempty"`
				Cve202664779  *struct{} `json:"CVE-2026-64779,omitempty"`
				Cve202664780  *struct{} `json:"CVE-2026-64780,omitempty"`
				Cve202664781  *struct{} `json:"CVE-2026-64781,omitempty"`
				Cve202664782  *struct{} `json:"CVE-2026-64782,omitempty"`
				Cve202664784  *struct{} `json:"CVE-2026-64784,omitempty"`
				Cve202664787  *struct{} `json:"CVE-2026-64787,omitempty"`
				Cve202665331  *struct{} `json:"CVE-2026-65331,omitempty"`
				Cve202665332  *struct{} `json:"CVE-2026-65332,omitempty"`
				Cve202665333  *struct{} `json:"CVE-2026-65333,omitempty"`
				Cve202665334  *struct{} `json:"CVE-2026-65334,omitempty"`
				Cve202665335  *struct{} `json:"CVE-2026-65335,omitempty"`
				Cve202665336  *struct{} `json:"CVE-2026-65336,omitempty"`
				Cve202665337  *struct{} `json:"CVE-2026-65337,omitempty"`
				Cve202665338  *struct{} `json:"CVE-2026-65338,omitempty"`
				Cve202665340  *struct{} `json:"CVE-2026-65340,omitempty"`
				Cve202665341  *struct{} `json:"CVE-2026-65341,omitempty"`
				Cve202665351  *struct{} `json:"CVE-2026-65351,omitempty"`
				Cve202665390  *struct{} `json:"CVE-2026-65390,omitempty"`
				Cve202665391  *struct{} `json:"CVE-2026-65391,omitempty"`
			} `json:"CVEs"`
			DaysSincePreviousRelease int       `json:"DaysSincePreviousRelease"`
			ProductName              string    `json:"ProductName"`
			ProductVersion           string    `json:"ProductVersion"`
			ReleaseDate              time.Time `json:"ReleaseDate"`
			ReleaseType              string    `json:"ReleaseType"`
			SecurityInfo             string    `json:"SecurityInfo"`
			UniqueCvEsCount          int       `json:"UniqueCVEsCount"`
			UpdateName               string    `json:"UpdateName"`
		} `json:"Latest"`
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
			CvEs struct {
				Cve202440857 *struct{} `json:"CVE-2024-40857,omitempty"`
				Cve202440866 *struct{} `json:"CVE-2024-40866,omitempty"`
				Cve202444155 *struct{} `json:"CVE-2024-44155,omitempty"`
				Cve202444187 *struct{} `json:"CVE-2024-44187,omitempty"`
				Cve202444192 *struct{} `json:"CVE-2024-44192,omitempty"`
				Cve202444202 *struct{} `json:"CVE-2024-44202,omitempty"`
				Cve202444212 *struct{} `json:"CVE-2024-44212,omitempty"`
				Cve202444229 *struct{} `json:"CVE-2024-44229,omitempty"`
				Cve202444244 *struct{} `json:"CVE-2024-44244,omitempty"`
				Cve202444246 *struct{} `json:"CVE-2024-44246,omitempty"`
				Cve202444259 *struct{} `json:"CVE-2024-44259,omitempty"`
				Cve202444296 *struct{} `json:"CVE-2024-44296,omitempty"`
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
				Cve202454467 *struct{} `json:"CVE-2024-54467,omitempty"`
				Cve202454479 *struct{} `json:"CVE-2024-54479,omitempty"`
				Cve202454502 *struct{} `json:"CVE-2024-54502,omitempty"`
				Cve202454505 *struct{} `json:"CVE-2024-54505,omitempty"`
				Cve202454508 *struct{} `json:"CVE-2024-54508,omitempty"`
				Cve202454534 *struct{} `json:"CVE-2024-54534,omitempty"`
				Cve202454542 *struct{} `json:"CVE-2024-54542,omitempty"`
				Cve202454543 *struct{} `json:"CVE-2024-54543,omitempty"`
				Cve20248906  *struct{} `json:"CVE-2024-8906,omitempty"`
				Cve202514174 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2025-14174,omitempty"`
				Cve202524113 *struct{} `json:"CVE-2025-24113,omitempty"`
				Cve202524128 *struct{} `json:"CVE-2025-24128,omitempty"`
				Cve202524143 *struct{} `json:"CVE-2025-24143,omitempty"`
				Cve202524150 *struct{} `json:"CVE-2025-24150,omitempty"`
				Cve202524158 *struct{} `json:"CVE-2025-24158,omitempty"`
				Cve202524162 *struct{} `json:"CVE-2025-24162,omitempty"`
				Cve202524167 *struct{} `json:"CVE-2025-24167,omitempty"`
				Cve202524169 *struct{} `json:"CVE-2025-24169,omitempty"`
				Cve202524180 *struct{} `json:"CVE-2025-24180,omitempty"`
				Cve202524188 *struct{} `json:"CVE-2025-24188,omitempty"`
				Cve202524189 *struct{} `json:"CVE-2025-24189,omitempty"`
				Cve202524192 *struct{} `json:"CVE-2025-24192,omitempty"`
				Cve202524201 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2025-24201,omitempty"`
				Cve202524208 *struct{} `json:"CVE-2025-24208,omitempty"`
				Cve202524209 *struct{} `json:"CVE-2025-24209,omitempty"`
				Cve202524213 *struct{} `json:"CVE-2025-24213,omitempty"`
				Cve202524216 *struct{} `json:"CVE-2025-24216,omitempty"`
				Cve202524223 *struct{} `json:"CVE-2025-24223,omitempty"`
				Cve202524264 *struct{} `json:"CVE-2025-24264,omitempty"`
				Cve202530425 *struct{} `json:"CVE-2025-30425,omitempty"`
				Cve202530427 *struct{} `json:"CVE-2025-30427,omitempty"`
				Cve202530466 *struct{} `json:"CVE-2025-30466,omitempty"`
				Cve202530467 *struct{} `json:"CVE-2025-30467,omitempty"`
				Cve202531184 *struct{} `json:"CVE-2025-31184,omitempty"`
				Cve202531192 *struct{} `json:"CVE-2025-31192,omitempty"`
				Cve202531204 *struct{} `json:"CVE-2025-31204,omitempty"`
				Cve202531205 *struct{} `json:"CVE-2025-31205,omitempty"`
				Cve202531206 *struct{} `json:"CVE-2025-31206,omitempty"`
				Cve202531215 *struct{} `json:"CVE-2025-31215,omitempty"`
				Cve202531217 *struct{} `json:"CVE-2025-31217,omitempty"`
				Cve202531223 *struct{} `json:"CVE-2025-31223,omitempty"`
				Cve202531238 *struct{} `json:"CVE-2025-31238,omitempty"`
				Cve202531254 *struct{} `json:"CVE-2025-31254,omitempty"`
				Cve202531257 *struct{} `json:"CVE-2025-31257,omitempty"`
				Cve202531266 *struct{} `json:"CVE-2025-31266,omitempty"`
				Cve202531273 *struct{} `json:"CVE-2025-31273,omitempty"`
				Cve202531277 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2025-31277,omitempty"`
				Cve202531278 *struct{} `json:"CVE-2025-31278,omitempty"`
				Cve202543211 *struct{} `json:"CVE-2025-43211,omitempty"`
				Cve202543212 *struct{} `json:"CVE-2025-43212,omitempty"`
				Cve202543213 *struct{} `json:"CVE-2025-43213,omitempty"`
				Cve202543214 *struct{} `json:"CVE-2025-43214,omitempty"`
				Cve202543216 *struct{} `json:"CVE-2025-43216,omitempty"`
				Cve202543227 *struct{} `json:"CVE-2025-43227,omitempty"`
				Cve202543228 *struct{} `json:"CVE-2025-43228,omitempty"`
				Cve202543229 *struct{} `json:"CVE-2025-43229,omitempty"`
				Cve202543240 *struct{} `json:"CVE-2025-43240,omitempty"`
				Cve202543265 *struct{} `json:"CVE-2025-43265,omitempty"`
				Cve202543272 *struct{} `json:"CVE-2025-43272,omitempty"`
				Cve202543327 *struct{} `json:"CVE-2025-43327,omitempty"`
				Cve202543342 *struct{} `json:"CVE-2025-43342,omitempty"`
				Cve202543343 *struct{} `json:"CVE-2025-43343,omitempty"`
				Cve202543356 *struct{} `json:"CVE-2025-43356,omitempty"`
				Cve202543368 *struct{} `json:"CVE-2025-43368,omitempty"`
				Cve202543376 *struct{} `json:"CVE-2025-43376,omitempty"`
				Cve202543392 *struct{} `json:"CVE-2025-43392,omitempty"`
				Cve202543419 *struct{} `json:"CVE-2025-43419,omitempty"`
				Cve202543421 *struct{} `json:"CVE-2025-43421,omitempty"`
				Cve202543425 *struct{} `json:"CVE-2025-43425,omitempty"`
				Cve202543427 *struct{} `json:"CVE-2025-43427,omitempty"`
				Cve202543429 *struct{} `json:"CVE-2025-43429,omitempty"`
				Cve202543430 *struct{} `json:"CVE-2025-43430,omitempty"`
				Cve202543431 *struct{} `json:"CVE-2025-43431,omitempty"`
				Cve202543432 *struct{} `json:"CVE-2025-43432,omitempty"`
				Cve202543433 *struct{} `json:"CVE-2025-43433,omitempty"`
				Cve202543434 *struct{} `json:"CVE-2025-43434,omitempty"`
				Cve202543435 *struct{} `json:"CVE-2025-43435,omitempty"`
				Cve202543438 *struct{} `json:"CVE-2025-43438,omitempty"`
				Cve202543440 *struct{} `json:"CVE-2025-43440,omitempty"`
				Cve202543441 *struct{} `json:"CVE-2025-43441,omitempty"`
				Cve202543443 *struct{} `json:"CVE-2025-43443,omitempty"`
				Cve202543457 *struct{} `json:"CVE-2025-43457,omitempty"`
				Cve202543458 *struct{} `json:"CVE-2025-43458,omitempty"`
				Cve202543480 *struct{} `json:"CVE-2025-43480,omitempty"`
				Cve202543493 *struct{} `json:"CVE-2025-43493,omitempty"`
				Cve202543501 *struct{} `json:"CVE-2025-43501,omitempty"`
				Cve202543502 *struct{} `json:"CVE-2025-43502,omitempty"`
				Cve202543503 *struct{} `json:"CVE-2025-43503,omitempty"`
				Cve202543511 *struct{} `json:"CVE-2025-43511,omitempty"`
				Cve202543526 *struct{} `json:"CVE-2025-43526,omitempty"`
				Cve202543529 *struct {
					ActivelyExploited      bool   `json:"ActivelyExploited"`
					AppleExploitationNotes string `json:"AppleExploitationNotes"`
					InKev                  bool   `json:"InKEV"`
					Nisturl                string `json:"NISTURL"`
				} `json:"CVE-2025-43529,omitempty"`
				Cve202543531 *struct{} `json:"CVE-2025-43531,omitempty"`
				Cve202543535 *struct{} `json:"CVE-2025-43535,omitempty"`
				Cve202543536 *struct{} `json:"CVE-2025-43536,omitempty"`
				Cve202543541 *struct{} `json:"CVE-2025-43541,omitempty"`
				Cve202546282 *struct{} `json:"CVE-2025-46282,omitempty"`
				Cve202546298 *struct{} `json:"CVE-2025-46298,omitempty"`
				Cve202546299 *struct{} `json:"CVE-2025-46299,omitempty"`
				Cve20256558  *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2025-6558,omitempty"`
				Cve20257424   *struct{} `json:"CVE-2025-7424,omitempty"`
				Cve20257425   *struct{} `json:"CVE-2025-7425,omitempty"`
				Cve2026112599 *struct{} `json:"CVE-2026-112599,omitempty"`
				Cve2026112615 *struct{} `json:"CVE-2026-112615,omitempty"`
				Cve2026112621 *struct{} `json:"CVE-2026-112621,omitempty"`
				Cve2026112623 *struct{} `json:"CVE-2026-112623,omitempty"`
				Cve2026112626 *struct{} `json:"CVE-2026-112626,omitempty"`
				Cve2026112637 *struct{} `json:"CVE-2026-112637,omitempty"`
				Cve2026112639 *struct{} `json:"CVE-2026-112639,omitempty"`
				Cve2026112640 *struct{} `json:"CVE-2026-112640,omitempty"`
				Cve2026112651 *struct{} `json:"CVE-2026-112651,omitempty"`
				Cve2026112653 *struct{} `json:"CVE-2026-112653,omitempty"`
				Cve2026112654 *struct{} `json:"CVE-2026-112654,omitempty"`
				Cve2026112655 *struct{} `json:"CVE-2026-112655,omitempty"`
				Cve2026112659 *struct{} `json:"CVE-2026-112659,omitempty"`
				Cve2026112666 *struct{} `json:"CVE-2026-112666,omitempty"`
				Cve2026112669 *struct{} `json:"CVE-2026-112669,omitempty"`
				Cve2026112673 *struct{} `json:"CVE-2026-112673,omitempty"`
				Cve2026112680 *struct{} `json:"CVE-2026-112680,omitempty"`
				Cve2026112684 *struct{} `json:"CVE-2026-112684,omitempty"`
				Cve2026112686 *struct{} `json:"CVE-2026-112686,omitempty"`
				Cve2026112693 *struct{} `json:"CVE-2026-112693,omitempty"`
				Cve2026112695 *struct{} `json:"CVE-2026-112695,omitempty"`
				Cve2026112697 *struct{} `json:"CVE-2026-112697,omitempty"`
				Cve2026112699 *struct{} `json:"CVE-2026-112699,omitempty"`
				Cve2026112702 *struct{} `json:"CVE-2026-112702,omitempty"`
				Cve2026113897 *struct{} `json:"CVE-2026-113897,omitempty"`
				Cve2026113901 *struct{} `json:"CVE-2026-113901,omitempty"`
				Cve2026113903 *struct{} `json:"CVE-2026-113903,omitempty"`
				Cve2026113904 *struct{} `json:"CVE-2026-113904,omitempty"`
				Cve2026113949 *struct{} `json:"CVE-2026-113949,omitempty"`
				Cve2026113952 *struct{} `json:"CVE-2026-113952,omitempty"`
				Cve2026125350 *struct {
					ActivelyExploited bool   `json:"ActivelyExploited"`
					InKev             bool   `json:"InKEV"`
					Nisturl           string `json:"NISTURL"`
				} `json:"CVE-2026-125350,omitempty"`
				Cve2026132361 *struct{} `json:"CVE-2026-132361,omitempty"`
				Cve2026132374 *struct{} `json:"CVE-2026-132374,omitempty"`
				Cve2026132406 *struct{} `json:"CVE-2026-132406,omitempty"`
				Cve2026132408 *struct{} `json:"CVE-2026-132408,omitempty"`
				Cve2026132411 *struct{} `json:"CVE-2026-132411,omitempty"`
				Cve2026132415 *struct{} `json:"CVE-2026-132415,omitempty"`
				Cve2026132452 *struct{} `json:"CVE-2026-132452,omitempty"`
				Cve2026132509 *struct{} `json:"CVE-2026-132509,omitempty"`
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
				Cve2026132525 *struct{} `json:"CVE-2026-132525,omitempty"`
				Cve2026132528 *struct{} `json:"CVE-2026-132528,omitempty"`
				Cve2026145377 *struct{} `json:"CVE-2026-145377,omitempty"`
				Cve2026145397 *struct{} `json:"CVE-2026-145397,omitempty"`
				Cve2026145404 *struct{} `json:"CVE-2026-145404,omitempty"`
				Cve2026145405 *struct{} `json:"CVE-2026-145405,omitempty"`
				Cve2026145406 *struct{} `json:"CVE-2026-145406,omitempty"`
				Cve2026145407 *struct{} `json:"CVE-2026-145407,omitempty"`
				Cve2026145409 *struct{} `json:"CVE-2026-145409,omitempty"`
				Cve2026145410 *struct{} `json:"CVE-2026-145410,omitempty"`
				Cve2026145416 *struct{} `json:"CVE-2026-145416,omitempty"`
				Cve2026145424 *struct{} `json:"CVE-2026-145424,omitempty"`
				Cve202620608  *struct{} `json:"CVE-2026-20608,omitempty"`
				Cve202620635  *struct{} `json:"CVE-2026-20635,omitempty"`
				Cve202620636  *struct{} `json:"CVE-2026-20636,omitempty"`
				Cve202620643  *struct{} `json:"CVE-2026-20643,omitempty"`
				Cve202620644  *struct{} `json:"CVE-2026-20644,omitempty"`
				Cve202620652  *struct{} `json:"CVE-2026-20652,omitempty"`
				Cve202620656  *struct{} `json:"CVE-2026-20656,omitempty"`
				Cve202620660  *struct{} `json:"CVE-2026-20660,omitempty"`
				Cve202620664  *struct{} `json:"CVE-2026-20664,omitempty"`
				Cve202620665  *struct{} `json:"CVE-2026-20665,omitempty"`
				Cve202620676  *struct{} `json:"CVE-2026-20676,omitempty"`
				Cve202620691  *struct{} `json:"CVE-2026-20691,omitempty"`
				Cve202628847  *struct{} `json:"CVE-2026-28847,omitempty"`
				Cve202628857  *struct{} `json:"CVE-2026-28857,omitempty"`
				Cve202628859  *struct{} `json:"CVE-2026-28859,omitempty"`
				Cve202628861  *struct{} `json:"CVE-2026-28861,omitempty"`
				Cve202628871  *struct{} `json:"CVE-2026-28871,omitempty"`
				Cve202628883  *struct{} `json:"CVE-2026-28883,omitempty"`
				Cve202628901  *struct{} `json:"CVE-2026-28901,omitempty"`
				Cve202628902  *struct{} `json:"CVE-2026-28902,omitempty"`
				Cve202628903  *struct{} `json:"CVE-2026-28903,omitempty"`
				Cve202628904  *struct{} `json:"CVE-2026-28904,omitempty"`
				Cve202628905  *struct{} `json:"CVE-2026-28905,omitempty"`
				Cve202628907  *struct{} `json:"CVE-2026-28907,omitempty"`
				Cve202628913  *struct{} `json:"CVE-2026-28913,omitempty"`
				Cve202628917  *struct{} `json:"CVE-2026-28917,omitempty"`
				Cve202628942  *struct{} `json:"CVE-2026-28942,omitempty"`
				Cve202628944  *struct{} `json:"CVE-2026-28944,omitempty"`
				Cve202628946  *struct{} `json:"CVE-2026-28946,omitempty"`
				Cve202628947  *struct{} `json:"CVE-2026-28947,omitempty"`
				Cve202628953  *struct{} `json:"CVE-2026-28953,omitempty"`
				Cve202628955  *struct{} `json:"CVE-2026-28955,omitempty"`
				Cve202628958  *struct{} `json:"CVE-2026-28958,omitempty"`
				Cve202628962  *struct{} `json:"CVE-2026-28962,omitempty"`
				Cve202628971  *struct{} `json:"CVE-2026-28971,omitempty"`
				Cve202628979  *struct{} `json:"CVE-2026-28979,omitempty"`
				Cve202628984  *struct{} `json:"CVE-2026-28984,omitempty"`
				Cve202639872  *struct{} `json:"CVE-2026-39872,omitempty"`
				Cve202643658  *struct{} `json:"CVE-2026-43658,omitempty"`
				Cve202643660  *struct{} `json:"CVE-2026-43660,omitempty"`
				Cve202643663  *struct{} `json:"CVE-2026-43663,omitempty"`
				Cve202643670  *struct{} `json:"CVE-2026-43670,omitempty"`
				Cve202643676  *struct{} `json:"CVE-2026-43676,omitempty"`
				Cve202643699  *struct{} `json:"CVE-2026-43699,omitempty"`
				Cve202643700  *struct{} `json:"CVE-2026-43700,omitempty"`
				Cve202643701  *struct{} `json:"CVE-2026-43701,omitempty"`
				Cve202643704  *struct{} `json:"CVE-2026-43704,omitempty"`
				Cve202643705  *struct{} `json:"CVE-2026-43705,omitempty"`
				Cve202643707  *struct{} `json:"CVE-2026-43707,omitempty"`
				Cve202643708  *struct{} `json:"CVE-2026-43708,omitempty"`
				Cve202643709  *struct{} `json:"CVE-2026-43709,omitempty"`
				Cve202643712  *struct{} `json:"CVE-2026-43712,omitempty"`
				Cve202643713  *struct{} `json:"CVE-2026-43713,omitempty"`
				Cve202643715  *struct{} `json:"CVE-2026-43715,omitempty"`
				Cve202643716  *struct{} `json:"CVE-2026-43716,omitempty"`
				Cve202643717  *struct{} `json:"CVE-2026-43717,omitempty"`
				Cve202643718  *struct{} `json:"CVE-2026-43718,omitempty"`
				Cve202643720  *struct{} `json:"CVE-2026-43720,omitempty"`
				Cve202643721  *struct{} `json:"CVE-2026-43721,omitempty"`
				Cve202643725  *struct{} `json:"CVE-2026-43725,omitempty"`
				Cve202643726  *struct{} `json:"CVE-2026-43726,omitempty"`
				Cve202643727  *struct{} `json:"CVE-2026-43727,omitempty"`
				Cve202643731  *struct{} `json:"CVE-2026-43731,omitempty"`
				Cve202643732  *struct{} `json:"CVE-2026-43732,omitempty"`
				Cve202643734  *struct{} `json:"CVE-2026-43734,omitempty"`
				Cve202643735  *struct{} `json:"CVE-2026-43735,omitempty"`
				Cve202643740  *struct{} `json:"CVE-2026-43740,omitempty"`
				Cve202643742  *struct{} `json:"CVE-2026-43742,omitempty"`
				Cve202643745  *struct{} `json:"CVE-2026-43745,omitempty"`
				Cve202643746  *struct{} `json:"CVE-2026-43746,omitempty"`
				Cve202643792  *struct{} `json:"CVE-2026-43792,omitempty"`
				Cve202643794  *struct{} `json:"CVE-2026-43794,omitempty"`
				Cve202643795  *struct{} `json:"CVE-2026-43795,omitempty"`
				Cve202643804  *struct{} `json:"CVE-2026-43804,omitempty"`
				Cve202643821  *struct{} `json:"CVE-2026-43821,omitempty"`
				Cve202664713  *struct{} `json:"CVE-2026-64713,omitempty"`
				Cve202664715  *struct{} `json:"CVE-2026-64715,omitempty"`
				Cve202664718  *struct{} `json:"CVE-2026-64718,omitempty"`
				Cve202664719  *struct{} `json:"CVE-2026-64719,omitempty"`
				Cve202664728  *struct{} `json:"CVE-2026-64728,omitempty"`
				Cve202664730  *struct{} `json:"CVE-2026-64730,omitempty"`
				Cve202664753  *struct{} `json:"CVE-2026-64753,omitempty"`
				Cve202664757  *struct{} `json:"CVE-2026-64757,omitempty"`
				Cve202664778  *struct{} `json:"CVE-2026-64778,omitempty"`
				Cve202664779  *struct{} `json:"CVE-2026-64779,omitempty"`
				Cve202664780  *struct{} `json:"CVE-2026-64780,omitempty"`
				Cve202664781  *struct{} `json:"CVE-2026-64781,omitempty"`
				Cve202664782  *struct{} `json:"CVE-2026-64782,omitempty"`
				Cve202664783  *struct{} `json:"CVE-2026-64783,omitempty"`
				Cve202664784  *struct{} `json:"CVE-2026-64784,omitempty"`
				Cve202664787  *struct{} `json:"CVE-2026-64787,omitempty"`
				Cve202665331  *struct{} `json:"CVE-2026-65331,omitempty"`
				Cve202665332  *struct{} `json:"CVE-2026-65332,omitempty"`
				Cve202665333  *struct{} `json:"CVE-2026-65333,omitempty"`
				Cve202665334  *struct{} `json:"CVE-2026-65334,omitempty"`
				Cve202665335  *struct{} `json:"CVE-2026-65335,omitempty"`
				Cve202665336  *struct{} `json:"CVE-2026-65336,omitempty"`
				Cve202665337  *struct{} `json:"CVE-2026-65337,omitempty"`
				Cve202665338  *struct{} `json:"CVE-2026-65338,omitempty"`
				Cve202665340  *struct{} `json:"CVE-2026-65340,omitempty"`
				Cve202665341  *struct{} `json:"CVE-2026-65341,omitempty"`
				Cve202665351  *struct{} `json:"CVE-2026-65351,omitempty"`
				Cve202665390  *struct{} `json:"CVE-2026-65390,omitempty"`
				Cve202665391  *struct{} `json:"CVE-2026-65391,omitempty"`
				Cve202684518  *struct{} `json:"CVE-2026-84518,omitempty"`
				Cve202684635  *struct{} `json:"CVE-2026-84635,omitempty"`
				Cve202686872  *struct{} `json:"CVE-2026-86872,omitempty"`
				Cve202686897  *struct{} `json:"CVE-2026-86897,omitempty"`
				Cve202686898  *struct{} `json:"CVE-2026-86898,omitempty"`
				Cve202686922  *struct{} `json:"CVE-2026-86922,omitempty"`
				Cve202686973  *struct{} `json:"CVE-2026-86973,omitempty"`
				Cve202686974  *struct{} `json:"CVE-2026-86974,omitempty"`
				Cve202686985  *struct{} `json:"CVE-2026-86985,omitempty"`
				Cve202686986  *struct{} `json:"CVE-2026-86986,omitempty"`
			} `json:"CVEs"`
			DaysSincePreviousRelease int       `json:"DaysSincePreviousRelease,omitempty"`
			ProductName              string    `json:"ProductName"`
			ProductVersion           string    `json:"ProductVersion"`
			ReleaseDate              time.Time `json:"ReleaseDate"`
			ReleaseType              string    `json:"ReleaseType"`
			SecurityInfo             string    `json:"SecurityInfo"`
			UniqueCvEsCount          int       `json:"UniqueCVEsCount"`
			UpdateName               string    `json:"UpdateName"`
		} `json:"SecurityReleases"`
	} `json:"AppVersions"`
	CveDetails struct {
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
		Cve202686872 struct {
			Apple struct {
				Advisory     string `json:"Advisory"`
				AvailableFor string `json:"AvailableFor"`
				Component    string `json:"Component"`
				Description  string `json:"Description"`
				Impact       string `json:"Impact"`
			} `json:"Apple"`
			Exploited bool `json:"Exploited"`
		} `json:"CVE-2026-86872"`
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
	} `json:"CVEDetails"`
	Sources struct {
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
