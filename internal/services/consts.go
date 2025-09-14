package services

var OperatingSystemSKUConst = map[int32]string{
	0:   "PRODUCT_UNDEFINED",                         // Undefined
	1:   "PRODUCT_ULTIMATE",                          // Ultimate Edition, e.g. Windows Vista Ultimate.
	2:   "PRODUCT_HOME_BASIC",                        // Home Basic Edition
	3:   "PRODUCT_HOME_PREMIUM",                      // Home Premium Edition
	4:   "PRODUCT_ENTERPRISE",                        // Enterprise Edition
	6:   "PRODUCT_BUSINESS",                          // Business Edition
	7:   "PRODUCT_STANDARD_SERVER",                   // Windows Server Standard Edition (Desktop Experience installation)
	8:   "PRODUCT_DATACENTER_SERVER",                 // Windows Server Datacenter Edition (Desktop Experience installation)
	9:   "PRODUCT_SMALLBUSINESS_SERVER",              // Small Business Server Edition
	10:  "PRODUCT_ENTERPRISE_SERVER",                 // Enterprise Server Edition
	11:  "PRODUCT_STARTER",                           // Starter Edition
	12:  "PRODUCT_DATACENTER_SERVER_CORE",            // Datacenter Server Core Edition
	13:  "PRODUCT_STANDARD_SERVER_CORE",              // Standard Server Core Edition
	14:  "PRODUCT_ENTERPRISE_SERVER_CORE",            // Enterprise Server Core Edition
	17:  "PRODUCT_WEB_SERVER",                        // Web Server Edition
	19:  "PRODUCT_HOME_SERVER",                       // Home Server Edition
	20:  "PRODUCT_STORAGE_EXPRESS_SERVER",            // Storage Express Server Edition
	21:  "PRODUCT_STORAGE_STANDARD_SERVER",           // Windows Storage Server Standard Edition (Desktop Experience installation)
	22:  "PRODUCT_STORAGE_WORKGROUP_SERVER",          // Windows Storage Server Workgroup Edition (Desktop Experience installation)
	23:  "PRODUCT_STORAGE_ENTERPRISE_SERVER",         // Storage Enterprise Server Edition
	24:  "PRODUCT_SERVER_FOR_SMALLBUSINESS",          // Server For Small Business Edition
	25:  "PRODUCT_SMALLBUSINESS_SERVER_PREMIUM",      // Small Business Server Premium Edition
	27:  "PRODUCT_ENTERPRISE_N",                      // Windows Enterprise Edition
	28:  "PRODUCT_ULTIMATE_N",                        // Windows Ultimate Edition
	29:  "PRODUCT_WEB_SERVER_CORE",                   // Windows Server Web Server Edition (Server Core installation)
	36:  "PRODUCT_STANDARD_SERVER_V",                 // Windows Server Standard Edition without Hyper-V
	37:  "PRODUCT_DATACENTER_SERVER_V",               // Windows Server Datacenter Edition without Hyper-V (full installation)
	38:  "PRODUCT_ENTERPRISE_SERVER_V",               // Windows Server Enterprise Edition without Hyper-V (full installation)
	39:  "PRODUCT_DATACENTER_SERVER_CORE_V",          // Windows Server Datacenter Edition without Hyper-V (Server Core installation)
	40:  "PRODUCT_STANDARD_SERVER_CORE_V",            // Windows Server Standard Edition without Hyper-V (Server Core installation)
	41:  "PRODUCT_ENTERPRISE_SERVER_CORE_V",          // Windows Server Enterprise Edition without Hyper-V (Server Core installation)
	42:  "PRODUCT_HYPERV",                            // Microsoft Hyper-V Server
	43:  "PRODUCT_STORAGE_EXPRESS_SERVER_CORE",       // Storage Server Express Edition (Server Core installation)
	44:  "PRODUCT_STORAGE_STANDARD_SERVER_CORE",      // Storage Server Standard Edition (Server Core installation)
	45:  "PRODUCT_STORAGE_WORKGROUP_SERVER_CORE",     // Storage Server Workgroup Edition (Server Core installation)
	46:  "PRODUCT_STORAGE_ENTERPRISE_SERVER_CORE",    // Storage Server Enterprise Edition (Server Core installation)
	48:  "PRODUCT_PROFESSIONAL",                      // Windows Professional
	50:  "PRODUCT_SB_SOLUTION_SERVER",                // Windows Server Essentials (Desktop Experience installation)
	63:  "PRODUCT_SMALLBUSINESS_SERVER_PREMIUM_CORE", // Small Business Server Premium (Server Core installation)
	64:  "PRODUCT_CLUSTER_SERVER_V",                  // Windows Compute Cluster Server without Hyper-V
	97:  "PRODUCT_CORE_ARM",                          // Windows RT
	101: "PRODUCT_CORE",                              // Windows Home
	103: "PRODUCT_PROFESSIONAL_WMC",                  // Windows Professional with Media Center
	104: "PRODUCT_MOBILE_CORE",                       // Windows Mobile
	123: "PRODUCT_IOTUAP",                            // Windows IoT (Internet of Things) Core
	143: "PRODUCT_DATACENTER_NANO_SERVER",            // Windows Server Datacenter Edition (Nano Server installation)
	144: "PRODUCT_STANDARD_NANO_SERVER",              // Windows Server Standard Edition (Nano Server installation)
	147: "PRODUCT_DATACENTER_WS_SERVER_CORE",         // Windows Server Datacenter Edition (Server Core installation)
	148: "PRODUCT_STANDARD_WS_SERVER_CORE",           // Windows Server Standard Edition (Server Core installation)
	407: "PRODUCT_DATACENTER_SERVER_AZURE_EDITION",   // Windows Server Datacenter: Azure Edition
}

var OSLanguageConst = map[int32]string{
	1:     "Arabic",
	4:     "Chinese (Simplified)– China",
	9:     "English",
	1025:  "Arabic – Saudi Arabia",
	1026:  "Bulgarian",
	1027:  "Catalan",
	1028:  "Chinese (Traditional) – Taiwan",
	1029:  "jzech",
	1030:  "Danish",
	1031:  "German – Germany",
	1032:  "Greek",
	1033:  "English – United States",
	1034:  "Spanish – Traditional Sort",
	1035:  "Finnish",
	1036:  "French – France",
	1037:  "Hebrew",
	1038:  "Hungarian",
	1039:  "Icelandic",
	1040:  "Italian – Italy",
	1041:  "Japanese",
	1042:  "Korean",
	1043:  "Dutch – Netherlands",
	1044:  "Norwegian – Bokmal",
	1045:  "Polish",
	1046:  "Portuguese – Brazil",
	1047:  "Rhaeto-Romanic",
	1048:  "Romanian",
	1049:  "Russian",
	1050:  "Croatian",
	1051:  "Slovak",
	1052:  "Albanian",
	1053:  "Swedish",
	1054:  "Thai",
	1055:  "Turkish",
	1056:  "Urdu",
	1057:  "Indonesian",
	1058:  "Ukrainian",
	1059:  "Belarusian",
	1060:  "Slovenian",
	1061:  "Estonian",
	1062:  "Latvian",
	1063:  "Lithuanian",
	1065:  "Persian",
	1066:  "Vietnamese",
	1069:  "Basque (Basque)",
	1070:  "Serbian",
	1071:  "Macedonian (North Macedonia)",
	1072:  "Sutu",
	1073:  "Tsonga",
	1074:  "Tswana",
	1076:  "Xhosa",
	1077:  "Zulu",
	1078:  "Afrikaans",
	1080:  "Faeroese",
	1081:  "Hindi",
	1082:  "Maltese",
	1084:  "Scottish Gaelic (United Kingdom)",
	1085:  "Yiddish",
	1086:  "Malay – Malaysia",
	2049:  "Arabic – Iraq",
	2052:  "Chinese (Simplified) – PRC",
	2055:  "German – Switzerland",
	2057:  "English – United Kingdom",
	2058:  "Spanish – Mexico",
	2060:  "French – Belgium",
	2064:  "Italian – Switzerland",
	2067:  "Dutch – Belgium",
	2068:  "Norwegian – Nynorsk",
	2070:  "Portuguese – Portugal",
	2072:  "Romanian – Moldova",
	2073:  "Russian – Moldova",
	2074:  "Serbian – Latin",
	2077:  "Swedish – Finland",
	3073:  "Arabic – Egypt",
	3076:  "Chinese (Traditional) – Hong Kong SAR",
	3079:  "German – Austria",
	3081:  "English – Australia",
	3082:  "Spanish – International Sort",
	3084:  "French – Canada",
	3098:  "Serbian – Cyrillic",
	4097:  "Arabic – Libya",
	4100:  "Chinese (Simplified) – Singapore",
	4103:  "German – Luxembourg",
	4105:  "English – Canada",
	4106:  "Spanish – Guatemala",
	4108:  "French – Switzerland",
	5121:  "Arabic – Algeria",
	5127:  "German – Liechtenstein",
	5129:  "English – New Zealand",
	5130:  "Spanish – Costa Rica",
	5132:  "French – Luxembourg",
	6145:  "Arabic – Morocco",
	6153:  "English – Ireland",
	6154:  "Spanish – Panama",
	7169:  "Arabic – Tunisia",
	7177:  "English – South Africa",
	7178:  "Spanish – Dominican Republic",
	8193:  "Arabic – Oman",
	8201:  "English – Jamaica",
	8202:  "Spanish – Venezuela",
	9217:  "Arabic – Yemen",
	9226:  "Spanish – Colombia",
	10241: "Arabic – Syria",
	10249: "English – Belize",
	10250: "Spanish – Peru",
	11265: "Arabic – Jordan",
	11273: "English – Trinidad",
	11274: "Spanish – Argentina",
	12289: "Arabic – Lebanon",
	12298: "Spanish – Ecuador",
	13313: "Arabic – Kuwait",
	13322: "Spanish – Chile",
	14337: "Arabic – U.A.E.",
	14346: "Spanish – Uruguay",
	15361: "Arabic – Bahrain",
	15370: "Spanish – Paraguay",
	16385: "Arabic – Qatar",
	16394: "Spanish – Bolivia",
	17418: "Spanish – El Salvador",
	18442: "Spanish – Honduras",
	19466: "Spanish – Nicaragua",
	20490: "Spanish – Puerto Rico",
}

var SuiteMaskConst = map[int32]string{
	1:    "Small Business",
	2:    "Enterprise",
	4:    "BackOffice",
	8:    "Communications",
	16:   "Terminal Services",
	32:   "Small Business Restricted",
	64:   "Embedded Edition",
	128:  "Datacenter Edition",
	256:  "Single User",
	512:  "Home Edition",
	1024: "Web Server Edition",
}

var OSProductSuiteConst = map[int32]string{
	1:     "Microsoft Small Business Server was once installed, but may have been upgraded to another version of Windows.",
	2:     "Windows Server 2008 Enterprise is installed.",
	4:     "Windows BackOffice components are installed.",
	8:     "Communication Server is installed.",
	16:    "Terminal Services is installed.",
	32:    "Microsoft Small Business Server is installed with the restrictive client license.",
	64:    "Windows Embedded is installed.",
	128:   "A Datacenter edition is installed.",
	256:   "Terminal Services is installed, but only one interactive session is supported.",
	512:   "Windows Home Edition is installed.",
	1024:  "Web Server Edition is installed.",
	8192:  "Storage Server Edition is installed.",
	16384: "Compute Cluster Edition is installed. }",
}

var OSTypeConst = map[int32]string{
	0:  "Unknown",
	1:  "Other",
	2:  "MACOS",
	3:  "ATTUNIX",
	4:  "DGUX",
	5:  "DECNT",
	6:  "Digital Unix",
	7:  "OpenVMS",
	8:  "HPUX",
	9:  "AIX",
	10: "MVS",
	11: "OS400",
	12: "OS/2",
	13: "JavaVM",
	14: "MSDOS",
	15: "WIN3x",
	16: "WIN95",
	17: "WIN98",
	18: "WINNT",
	19: "WINCE",
	20: "NCR3000",
	21: "NetWare",
	22: "OSF",
	23: "DC/OS",
	24: "Reliant UNIX",
	25: "SCO UnixWare",
	26: "SCO OpenServer",
	27: "Sequent",
	28: "IRIX",
	29: "Solaris",
	30: "SunOS",
	31: "U6000",
	32: "ASERIES",
	33: "TandemNSK",
	34: "TandemNT",
	35: "BS2000",
	36: "LINUX",
	37: "Lynx",
	38: "XENIX",
	39: "VM/ESA",
	40: "Interactive UNIX",
	41: "BSDUNIX",
	42: "FreeBSD",
	43: "NetBSD",
	44: "GNU Hurd",
	45: "OS9",
	46: "MACH Kernel",
	47: "Inferno",
	48: "QNX",
	49: "EPOC",
	50: "IxWorks",
	51: "VxWorks",
	52: "MiNT",
	53: "BeOS",
	54: "HP MPE",
	55: "NextStep",
	56: "PalmPilot",
	57: "Rhapsody",
	58: "Windows 2000",
	59: "Dedicated",
	60: "OS/390",
	61: "VSE",
	62: "TPF",
}
