#!/usr/bin/env python3
"""Henter byer, øer og kommuner fra OpenStreetMap og skriver internal/place/places.csv.

Listen ændrer sig sjældent og hentes derfor kun, når den skal opdateres.
"""
import csv
import json
import pathlib
import urllib.parse
import urllib.request

# Øerne kommer først og uden kommune, for Overpass kan ikke pålideligt slå op, hvilken
# de ligger i. Holme er udeladt, fordi mange er sandbanker, bortset fra Christiansø.
# Alle andre steder står efter den kommune, de ligger i.
QUERY = """[out:json][timeout:170];
area["ISO3166-1"="DK"][admin_level=2]->.dk;
(
  nwr(area.dk)[place=island][name];
  nwr(area.dk)[place=islet][name="Christiansø"];
);
out tags bb;
rel(area.dk)[boundary=administrative][admin_level=7]->.all;
foreach.all->.m(
  .m out tags bb;
  .m map_to_area->.a;
  node(area.a)[place~"^(city|town|village|suburb|hamlet)$"][name];
  out;
);"""

url = "https://overpass-api.de/api/interpreter?" + urllib.parse.urlencode({"data": QUERY})
request = urllib.request.Request(url, headers={"User-Agent": "findfortiden-import/1.0"})
with urllib.request.urlopen(request, timeout=180) as response:
    elements = json.load(response)["elements"]

rows, islands, municipalities, municipality = [], 0, 0, ""
for e in elements:
    tags = e["tags"]
    name = " ".join(tags["name"].split())
    if tags.get("place") in ("island", "islet"):
        b = e.get("bounds") or {"minlon": e["lon"], "minlat": e["lat"], "maxlon": e["lon"], "maxlat": e["lat"]}
        islands += 1
        rows.append((name, "island", "", b["minlon"], b["minlat"], b["maxlon"], b["maxlat"]))
    elif e["type"] == "relation":
        b = e["bounds"]
        municipality = name
        municipalities += 1
        rows.append((name, "municipality", "", b["minlon"], b["minlat"], b["maxlon"], b["maxlat"]))
    else:
        rows.append((name, tags["place"], municipality, e["lon"], e["lat"], e["lon"], e["lat"]))

# Overpass svarer 200, også når en søgning er afbrudt.
if municipalities != 98 or islands < 80 or len(rows) < 8000:
    raise SystemExit(f"Ufuldstændigt svar: {municipalities} kommuner, {islands} øer og {len(rows)} steder i alt")

target = pathlib.Path(__file__).parent.parent / "internal/place/places.csv"
with target.open("w", newline="", encoding="utf-8") as f:
    out = csv.writer(f, lineterminator="\n")
    out.writerow(("name", "kind", "municipality", "west", "south", "east", "north"))
    out.writerows((*r[:3], *(f"{x:.4f}" for x in r[3:])) for r in sorted(rows))
print(f"{len(rows)} steder skrevet til {target}")
