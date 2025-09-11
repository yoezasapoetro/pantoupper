package services

import (
	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/microsoft/wmi/pkg/base/query"
	wmi "github.com/microsoft/wmi/pkg/wmiinstance"
	"github.com/microsoft/wmi/server2019/root/cimv2"
	"go.uber.org/zap"
)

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

type OperatingSystemInfo struct {
	BuildNumber            string
	BuildType              string
	Caption                string
	CountryCode            string
	CurrentTimeZone        int16
	InstallDate            string
	Locale                 string
	FreePhysicalMemory     uint64 // in KB
	LastBootUpTime         string
	LocalDateTime          string
	Manufacturer           string
	NumberOfUsers          uint32
	Organization           string
	OperatingSystemSKU     uint32
	OSArchitecture         string
	OSLanguage             uint32
	OSType                 uint32
	RegisteredUser         string
	SerialNumber           string
	SuiteMask              uint32
	TotalVisibleMemorySize uint64 // in KB
	Version                string
}

func (o *OperatingSystemInfo) SetBuildNumber(value string) {
	o.BuildNumber = value
}

func (o *OperatingSystemInfo) SetBuildType(value string) {
	o.BuildType = value
}

func (o *OperatingSystemInfo) SetCaption(value string) {
	o.Caption = value
}

func (o *OperatingSystemInfo) SetCountryCode(value string) {
	o.CountryCode = value
}

func (o *OperatingSystemInfo) SetCurrentTimeZone(value int16) {
	o.CurrentTimeZone = value
}

func (o *OperatingSystemInfo) SetInstallDate(value string) {
	o.InstallDate = value
}

func (o *OperatingSystemInfo) SetLocale(value string) {
	o.Locale = value
}

func (o *OperatingSystemInfo) SetFreePhysicalMemory(value uint64) {
	o.FreePhysicalMemory = value
}

func (o *OperatingSystemInfo) SetLastBootUpTime(value string) {
	o.LastBootUpTime = value
}

func (o *OperatingSystemInfo) SetLocalDateTime(value string) {
	o.LocalDateTime = value
}

func (o *OperatingSystemInfo) SetManufacturer(value string) {
	o.Manufacturer = value
}

func (o *OperatingSystemInfo) SetNumberOfUsers(value uint32) {
	o.NumberOfUsers = value
}

func (o *OperatingSystemInfo) SetOrganization(value string) {
	o.Organization = value
}

func (o *OperatingSystemInfo) SetOSArchitecture(value string) {
	o.OSArchitecture = value
}

func (o *OperatingSystemInfo) SetOSLanguage(value uint32) {
	o.OSLanguage = value
}

func (o *OperatingSystemInfo) SetOSType(value uint32) {
	o.OSType = value
}

func (o *OperatingSystemInfo) SetOperatingSystemSKU(value uint32) {
	o.OperatingSystemSKU = value
}

func (o *OperatingSystemInfo) SetRegisteredUser(value string) {
	o.RegisteredUser = value
}

func (o *OperatingSystemInfo) SetSerialNumber(value string) {
	o.SerialNumber = value
}

func (o *OperatingSystemInfo) SetSuiteMask(value uint32) {
	o.SuiteMask = value
}

func (o *OperatingSystemInfo) SetTotalVisibleMemorySize(value uint64) {
	o.TotalVisibleMemorySize = value
}

func (o *OperatingSystemInfo) SetVersion(value string) {
	o.Version = value
}

func createOSInfo() *OperatingSystemInfo {
	return &OperatingSystemInfo{}
}

type OperatingSystem struct {
	*cimv2.Win32_OperatingSystem
}

type OperatingSystemExtraction struct {
	instance *OperatingSystem
	errorBag *ErrInstances
	osInfo   *OperatingSystemInfo
	logger   *zap.Logger
}

func createOperatingSystem(instance *wmi.WmiInstance) (*OperatingSystem, error) {
	wmivm, err := cimv2.NewWin32_OperatingSystemEx1(instance)
	if err != nil {
		return nil, err
	}

	return &OperatingSystem{wmivm}, err
}

func makeOperatingSystemExtraction(instance *wmi.WmiInstance, logger *zap.Logger) *OperatingSystemExtraction {
	osInstance, err := createOperatingSystem(instance)
	_instance := &OperatingSystemExtraction{
		instance: osInstance,
		errorBag: createErrorHandlerFor("OperatingSystem"),
		osInfo:   createOSInfo(),
		logger:   logger,
	}

	if err != nil {
		_instance.errorBag.ErrorAppend(err, "Initialize failed")
	}

	return _instance
}

func (ose *OperatingSystemExtraction) Extract() (*OperatingSystemInfo, error) {
	osInfoFields := []string{
		"BuildNumber",
		"BuildType",
		"Caption",
		"CountryCode",
		"CurrentTimeZone",
		"InstallDate",
		"Locale",
		"FreePhysicalMemory",
		"LastBootUpTime",
		"LocalDateTime",
		"Manufacturer",
		"NumberOfUsers",
		"Organization",
		"OperatingSystemSKU",
		"OSLanguage",
		"OSType",
		"RegisteredUser",
		"SerialNumber",
		"SuiteMask",
		"TotalVisibleMemorySize",
		"Version",
	}

	instanceFieldsDeserialization(
		osInfoFields,
		ose.instance,
		ose.osInfo,
		ose.errorBag,
	)

	for _, err := range ose.errorBag.Errors {
		if err.Err != nil {
			return nil, err.Err
		}
	}

	return ose.osInfo, nil
}

type ComputerSystemInfo struct {
	BootupState         string
	Caption             string
	ChassisBootupState  uint16
	ChassisSKUNumber    string
	HypervisorPresent   bool
	Manufacturer        string
	Model               string
	PCSystemType        uint16
	PCSystemTypeEx      uint16
	PowerState          uint16
	SystemFamily        string
	SystemSKUNumber     string
	SystemType          string
	TotalPhysicalMemory uint64
}

type ComputerSystem struct {
	*cimv2.Win32_ComputerSystem
}

type ComputerSystemExtraction struct {
	instance *ComputerSystem
	errorBag *ErrInstances
	csInfo   *ComputerSystemInfo
	logger   *zap.Logger
}

func (c *ComputerSystemInfo) SetBootupState(value string) {
	c.BootupState = value
}

func (c *ComputerSystemInfo) SetCaption(value string) {
	c.Caption = value
}

func (c *ComputerSystemInfo) SetChassisBootupState(value uint16) {
	c.ChassisBootupState = value
}

func (c *ComputerSystemInfo) SetChassisSKUNumber(value string) {
	c.ChassisSKUNumber = value
}

func (c *ComputerSystemInfo) SetHypervisorPresent(value bool) {
	c.HypervisorPresent = value
}

func (c *ComputerSystemInfo) SetManufacturer(value string) {
	c.Manufacturer = value
}

func (c *ComputerSystemInfo) SetModel(value string) {
	c.Model = value
}

func (c *ComputerSystemInfo) SetPCSystemType(value uint16) {
	c.PCSystemType = value
}

func (c *ComputerSystemInfo) SetPCSystemTypeEx(value uint16) {
	c.PCSystemTypeEx = value
}

func (c *ComputerSystemInfo) SetPowerState(value uint16) {
	c.PowerState = value
}

func (c *ComputerSystemInfo) SetSystemFamily(value string) {
	c.SystemFamily = value
}

func (c *ComputerSystemInfo) SetSystemSKUNumber(value string) {
	c.SystemSKUNumber = value
}

func (c *ComputerSystemInfo) SetSystemType(value string) {
	c.SystemType = value
}

func (c *ComputerSystemInfo) SetTotalPhysicalMemory(value uint64) {
	c.TotalPhysicalMemory = value
}

func createComputerSystemInfo() *ComputerSystemInfo {
	return &ComputerSystemInfo{}
}

func createComputerSystem(instance *wmi.WmiInstance) (*ComputerSystem, error) {
	wmivm, err := cimv2.NewWin32_ComputerSystemEx1(instance)
	if err != nil {
		return nil, err
	}

	return &ComputerSystem{wmivm}, nil
}

func makeComputerSystemExtraction(instance *wmi.WmiInstance, logger *zap.Logger) *ComputerSystemExtraction {
	csInstance, err := createComputerSystem(instance)
	_instance := &ComputerSystemExtraction{
		instance: csInstance,
		errorBag: createErrorHandlerFor("ComputerSystem"),
		csInfo:   createComputerSystemInfo(),
		logger:   logger,
	}

	if err != nil {
		_instance.errorBag.ErrorAppend(err, "Initialize error")
	}

	return _instance
}

func (cse *ComputerSystemExtraction) Extract() (*ComputerSystemInfo, error) {
	csInfoFields := []string{
		"ChassisBootupState",
		"ChassisSKUNumber",
		"Caption",
		"Model",
		"Manufacturer",
		"SystemFamily",
		"HypervisorPresent",
		"PowerState",
		"TotalPhysicalMemory",
		"PCSystemType",
		"PCSystemTypeEx",
		"BootupState",
		"SystemSKUNumber",
		"SystemType",
	}

	instanceFieldsDeserialization(
		csInfoFields,
		cse.instance,
		cse.csInfo,
		cse.errorBag,
	)

	for _, errProp := range cse.errorBag.Errors {
		if errProp.Err != nil {
			return nil, errProp.Err
		}
	}

	return cse.csInfo, nil
}

// entrypoint
func GetOperatingSystemInfo(whost *host.WmiHost, logger *zap.Logger) (*OperatingSystemInfo, error) {
	q := query.NewWmiQuery("Win32_OperatingSystem")

	osInstances, err := instanceHandler(whost, q)
	if err != nil {
		return nil, err
	}

	defer osInstances.Close()

	var osInfo *OperatingSystemInfo

	for _, tmp := range osInstances {
		osInfo, err = makeOperatingSystemExtraction(tmp, logger).
			Extract()

		if err != nil {
			return nil, err
		}
	}

	return osInfo, nil
}

func GetComputerSystemInfo(whost *host.WmiHost, logger *zap.Logger) (*ComputerSystemInfo, error) {
	q := query.NewWmiQuery("Win32_ComputerSystem")

	csInstances, err := instanceHandler(whost, q)
	if err != nil {
		return nil, err
	}

	defer csInstances.Close()

	var csInfo *ComputerSystemInfo

	for _, tmp := range csInstances {
		csInfo, err = makeComputerSystemExtraction(tmp, logger).
			Extract()

		if err != nil {
			return nil, err
		}
	}

	return csInfo, nil
}
