package sites

type ID uint32

const (
	Unknown        ID = 0
	Aerobay        ID = 1
	AeroSpareParts ID = 2
	AircraftSpruce ID = 3
	AirPowerInc    ID = 4
	AJWEventory    ID = 5
	AllAero        ID = 6
	BoeingShop     ID = 7
	Dasi           ID = 8
	LASAero        ID = 9
	Proponent      ID = 10
	SatAir         ID = 11
	SCross         ID = 12
	SkySpares      ID = 13
	Wencor         ID = 14
)

func (id ID) String() string {
	switch id {
	case Aerobay:
		return "Aerobay"
	case AeroSpareParts:
		return "AeroSpareParts"
	case AircraftSpruce:
		return "AircraftSpruce"
	case AirPowerInc:
		return "AirPowerInc"
	case AJWEventory:
		return "AJWEventory"
	case AllAero:
		return "AllAero"
	case BoeingShop:
		return "BoeingShop"
	case Dasi:
		return "Dasi"
	case LASAero:
		return "LASAero"
	case Proponent:
		return "Proponent"
	case SatAir:
		return "SatAir"
	case SCross:
		return "SCross"
	case SkySpares:
		return "SkySpares"
	case Wencor:
		return "Wencor"
	default:
		return "Unknown"
	}
}

func (id ID) IsValid() bool {
	return id > Unknown && id <= Wencor
}
