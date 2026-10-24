package sites

type ID uint8

const (
	Aerobay ID = iota
	AeroSpareParts
	AircraftSpruce
	AirPowerInc
	AJWEventory
	AllAero
	BoeingShop
	Dasi
	LASAero
	Proponent
	SatAir
	SCross
	SkySpares
	Wencor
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
	switch id {
	case Aerobay, AeroSpareParts, AircraftSpruce, AirPowerInc,
		AJWEventory, AllAero, BoeingShop, Dasi, LASAero,
		Proponent, SatAir, SCross, SkySpares, Wencor:
		return true
	default:
		return false
	}
}
