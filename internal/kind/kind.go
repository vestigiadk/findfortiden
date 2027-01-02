// Package kind samler registerets mange anlægstyper i få grupper.
package kind

import (
	"slices"
	"strings"
)

// Other er gruppen for typer, som ikke er nævnt i members.
const Other = "Andet"

// Buildings er gruppen for fredede bygninger. Dens typer er guidens egne og står i internal/building/approved.csv.
const Buildings = "Fredede bygninger"

// Churches er gruppen for kirker. Dens typer er guidens egne og står i internal/church/churches.csv.
const Churches = "Kirker"

var members = map[string][]string{
	"Grave og gravhøje": {
		"Rundhøj", "Langhøj", "Gravrøse", "Tuegrav", "Megalitgrav (uspecificeret type)", "Stenkiste", "Stenbygget grav",
		"Dysse", "Jættestue", "Skibssætning", "Brandgrav", "Jordfæstegrav", "Moselig", "Begravelsesplads",
		"Begravelse, uspec undergruppe",
	},
	"Runesten og andre sten": {
		"Runesten", "Bautasten", "Skåltegn", "Helleristning/billedsten", "Sagnsten", "Stensætning", "Stenrække",
		"Røse (uspecificeret)", "Stenlægning/Stensamling", "Stenlægning/stensamling", "Indskrift",
	},
	"Borge og forsvar": {
		"Borg/Voldsted", "Skanse", "Befæstning", "Fæstningsanlæg", "Forsvarsvold", "Vandfyldt grav", "Voldgrav", "Batteri",
		"Militærvæsen, uspec undergruppe", "Militærdepot", "Skyttegrav", "Søfort", "Flådebase/-havn", "Sejlspærring",
		"Kampanlæg", "Beskyttelsesanlæg", "Øvelsesområde",
	},
	"Kirker, tro og sagn": {
		"Ødekirke", "Kirke", "Kapel", "Klosteranlæg", "Ødekirkegård", "Kirkegård", "Kors", "Helligkilde", "Kildeanlæg",
		"Kildeblok", "Sagntræ", "Højsagn", "Sten- og grenkast", "Depotfund", "Tro og tradition, uspec undergruppe",
	},
	"Mindesmærker og krigergrave": {"Genforeningssten", "Mindesmærke", "Krigergrav", "Gravsten"},
	"Færdsel og grænser": {
		"Milepæl/-sten", "Milepælhøj", "Kilometersten", "Vejmærke", "Bro", "Vejkiste", "Hulvej", "Vej", "Vejdæmning",
		"Hjulspor", "Vadested", "Trædesten", "Brolægning", "Bom", "Toldsted", "Jernbaneanlæg", "Vildtbaneafmærkning",
		"Stademærke", "Skelsten", "Skelsten (ejendom)", "Skelsten (offentlig administration)",
		"Skel (offentlig administration)", "Dige (amt/sogn)", "Dige (ejerlav)", "Sømærke", "Skibsbro", "Fortøjningspæl",
	},
	"Landbrug, vand og produktion": {
		"Saltudvinding", "Mølledæmning", "Mølledam", "Møllekanal", "Vandmølle", "Vindmølle", "Dæmning (uspecificeret)",
		"Kanal", "Brønd", "Dyrefold", "Led", "Hegn/gærde", "Markrøse", "Marksystem", "Dyrkningsspor", "Vandingsanlæg",
		"Grøft (afvanding)", "Afløbsrende", "Dige", "Dige (mark)", "Dige (skov)", "Dige (kystsikring)", "Kystsikring",
		"Skovbrug", "Trækul (fremstilling)", "Tegl (fremstilling)", "Kultanlæg", "Kalk (indvinding og forarbejdning)",
		"Tørv (gravning og produktion)", "Ler (indvinding og forarbejdning)", "Jern (udvinding og forabejdning)",
		"Trævarer (forarbejdning og fremstilling)", "Hørtørringsanlæg", "Brændsel", "Stenbrud", "Flintmine", "Værksted",
		"Fangstgrube", "Fiskegård", "Båd-/skibsværft", "Primær subsistens, uspec undergruppe",
	},
	"Bopladser og bygninger": {
		"Bosættelse, uspec undergruppe", "Skaldynge", "Kulturlag", "Varf", "Hus", "Gård", "Bygning", "Hovedbygning",
		"Herregårdsanlæg/Slot", "Embedsbolig", "Kælderanlæg", "Fiskebod", "Pinsebod", "Bådhus", "Kro", "Hospital",
		"Lystanlæg", "Bageovn", "Latrin og toilet", "Affaldsgrube", "Brandplet", "Tingsted", "Rettersted", "Handel",
		"Social og samfund, uspec undergruppe",
	},
	Buildings: {
		"Slot eller palæ", "Herregård", "Landsted", "Gård eller landhus", "Præstegård",
		"Kunstnerhus eller mindestue", "Byhus eller anden bygning", "Kirke eller kloster", "Rådhus eller tinghus",
		"Skole eller universitet", "Hospital eller stiftelse", "Museum eller bibliotek", "Teater eller forlystelse",
		"Sport og fritid", "Post- og telegrafbygning", "Brandstation eller sprøjtehus", "Jernbane eller lufthavn",
		"Havn og søfart", "Fyr", "Bro eller viadukt", "Mølle", "Vand- eller elværk", "Fabrik eller værksted",
		"Købmandsgård eller pakhus", "Handel og bank", "Kro eller hotel", "Fæstning eller kaserne",
		"Have eller plads", "Monument",
	},
	Churches: {"Kirkebygning", "Domkirke", "Rundkirke", "Kapel eller kirkesal"},
}

var (
	groupOf = map[string]string{}
	known   []string
)

func init() {
	for g, types := range members {
		for _, t := range types {
			groupOf[t] = g
			known = append(known, t)
		}
	}
	slices.Sort(known)
}

// Group returnerer gruppen for en anlægstype.
func Group(kind string) string {
	if g, ok := groupOf[strings.TrimSpace(kind)]; ok {
		return g
	}
	return Other
}

// Expand oversætter en blanding af typer og grupper til typer. Er gruppen Other
// med, returneres også de typer, som hører til de øvrige grupper.
func Expand(names []string) (types, notOther []string) {
	for _, n := range names {
		switch m, ok := members[n]; {
		case ok:
			types = append(types, m...)
		case n == Other:
			notOther = known
		default:
			types = append(types, n)
		}
	}
	return types, notOther
}
