"""Build engines/cities.json: India's cities and towns, for the City master.

Every City box in the ERP picks from this list plus the client's own cities
(item 563.1, engines/cities.go). Each line is [name, state, district, other
names], biggest first, so one typed letter offers the cities people mean.

Sources (Creative Commons Attribution 4.0, geonames.org):
    https://download.geonames.org/export/dump/cities500.zip
    https://download.geonames.org/export/dump/admin2Codes.txt

    py -I scripts/gen_cities.py <cities500.txt> <admin2Codes.txt> public/pin-directory.json engines/cities.json

Districts are spelled as public/pin-directory.json spells them, because a
picked city offers its district's PIN codes from that file.
"""
import difflib
import json
import re
import sys
import unicodedata

# GeoNames' state codes -> the names in engines/regions.go.
STATES = {
    "28": "West Bengal", "36": "Uttar Pradesh", "26": "Tripura", "40": "Telangana", "25": "Tamil Nadu",
    "29": "Sikkim", "24": "Rajasthan", "23": "Punjab", "22": "Puducherry", "21": "Odisha", "20": "Nagaland",
    "31": "Mizoram", "18": "Meghalaya", "17": "Manipur", "16": "Maharashtra", "35": "Madhya Pradesh",
    "14": "Lakshadweep", "13": "Kerala", "19": "Karnataka", "12": "Jammu and Kashmir", "11": "Himachal Pradesh",
    "10": "Haryana", "09": "Gujarat", "33": "Goa", "07": "Delhi", "05": "Chandigarh", "34": "Bihar",
    "03": "Assam", "30": "Arunachal Pradesh", "02": "Andhra Pradesh", "01": "Andaman and Nicobar Islands",
    "37": "Chhattisgarh", "38": "Jharkhand", "39": "Uttarakhand", "41": "Ladakh",
    "52": "Dadra and Nagar Haveli and Daman and Diu",
}

# Today's name, its state and the names people still type.
RENAMED = {
    ("Bengaluru", "Karnataka"): ["Bangalore"], ("Mysuru", "Karnataka"): ["Mysore"],
    ("Mangaluru", "Karnataka"): ["Mangalore"], ("Belagavi", "Karnataka"): ["Belgaum"],
    ("Hubballi", "Karnataka"): ["Hubli"], ("Kalaburagi", "Karnataka"): ["Gulbarga"],
    ("Ballari", "Karnataka"): ["Bellary"], ("Vijayapura", "Karnataka"): ["Bijapur"],
    ("Shivamogga", "Karnataka"): ["Shimoga"], ("Tumakuru", "Karnataka"): ["Tumkur"],
    ("Mumbai", "Maharashtra"): ["Bombay"], ("Pune", "Maharashtra"): ["Poona"],
    ("Chhatrapati Sambhajinagar", "Maharashtra"): ["Aurangabad", "Sambhajinagar"],
    ("Dharashiv", "Maharashtra"): ["Osmanabad"], ("Ahilyanagar", "Maharashtra"): ["Ahmednagar", "Ahmadnagar"],
    ("Chennai", "Tamil Nadu"): ["Madras"], ("Tiruchirappalli", "Tamil Nadu"): ["Trichy", "Tiruchchirappalli"],
    ("Coimbatore", "Tamil Nadu"): ["Kovai"], ("Thanjavur", "Tamil Nadu"): ["Tanjore"],
    ("Thoothukudi", "Tamil Nadu"): ["Tuticorin"], ("Udhagamandalam", "Tamil Nadu"): ["Ooty"],
    ("Kolkata", "West Bengal"): ["Calcutta"], ("Bardhaman", "West Bengal"): ["Burdwan", "Barddhaman"],
    ("Thiruvananthapuram", "Kerala"): ["Trivandrum"], ("Kochi", "Kerala"): ["Cochin"],
    ("Kozhikode", "Kerala"): ["Calicut"], ("Thrissur", "Kerala"): ["Trichur"], ("Kollam", "Kerala"): ["Quilon"],
    ("Alappuzha", "Kerala"): ["Alleppey"], ("Palakkad", "Kerala"): ["Palghat"], ("Kannur", "Kerala"): ["Cannanore"],
    ("Visakhapatnam", "Andhra Pradesh"): ["Vizag"], ("Rajamahendravaram", "Andhra Pradesh"): ["Rajahmundry"],
    ("Vadodara", "Gujarat"): ["Baroda"], ("Ahmedabad", "Gujarat"): ["Ahmadabad"], ("Bharuch", "Gujarat"): ["Broach"],
    ("Gurugram", "Haryana"): ["Gurgaon"], ("Nuh", "Haryana"): ["Mewat"],
    ("Prayagraj", "Uttar Pradesh"): ["Allahabad"], ("Varanasi", "Uttar Pradesh"): ["Banaras", "Benares", "Kashi"],
    ("Kanpur", "Uttar Pradesh"): ["Cawnpore"], ("Ayodhya", "Uttar Pradesh"): ["Faizabad"],
    ("Puducherry", "Puducherry"): ["Pondicherry"], ("Shimla", "Himachal Pradesh"): ["Simla"],
    ("Guwahati", "Assam"): ["Gauhati"], ("Panaji", "Goa"): ["Panjim"], ("Margao", "Goa"): ["Madgaon"],
    ("Vasco da Gama", "Goa"): ["Vasco"], ("Indore", "Madhya Pradesh"): [], ("Narmadapuram", "Madhya Pradesh"): ["Hoshangabad"],
    ("New Delhi", "Delhi"): [], ("Delhi", "Delhi"): [], ("Noida", "Uttar Pradesh"): [],
}
# GeoNames' district -> the PIN list's, where the spelling is too far apart to
# match by itself, or the district is newer than the PIN list.
DISTRICTS = {
    "Belgaum": "Belagavi", "Bangalore Urban": "Bengaluru Urban", "Bangalore Rural": "Bengaluru Rural",
    "Mysore": "Mysuru", "Gulbarga": "Kalaburagi", "Bijapur": "Vijayapura", "Vijayanagar": "Ballari",
    "Raigarh": "Raigad", "Bid": "Beed", "Thoothukkudi": "Tuticorin", "Tirunelveli Kattabo": "Tirunelveli",
    "Haora": "Howrah", "Hugli": "Hooghly", "North 24 Parganas": "24 Paraganas North",
    "South 24 Parganas": "24 Paraganas South", "Paschim Medinipur": "Medinipur West",
    "Purba Medinipur": "Medinipur East", "Uttar Dinajpur": "Dinajpur Uttar", "Dakshin Dinajpur": "Dinajpur Dakshin",
    "Kutch": "Kachchh", "Ajitgarh": "S.A.S Nagar", "Muktsar": "Sri Muktsar Sahib", "Nellore": "Spsr Nellore",
    "Tirupati": "Chittoor", "Annamayya": "Chittoor", "Eluru": "West Godavari", "Kakinada": "East Godavari",
    "Konaseema": "East Godavari", "Nandyal": "Kurnool", "Anakapalli": "Visakhapatanam",
    "Alluri Sitharama Raju": "Visakhapatanam", "NTR": "Krishna", "Sri Sathya Sai": "Anantapur",
    "Bapatla": "Guntur", "Palnadu": "Guntur", "Parvathipuram Manyam": "Vizianagaram",
    "Hanamkonda": "Warangal Urban", "Lakshadweep": "Lakshadweep District", "Leh": "Leh Ladakh",
    "Subarnapur": "Sonepur", "Punch": "Poonch", "Puducherry": "Pondicherry", "Kanpur": "Kanpur Nagar",
}
NOT_A_CITY = {("Rasapudipalem", "Andhra Pradesh"), ("Kanayannur", "Kerala"), ("Punasa", "Madhya Pradesh"),
              ("Nowrangapur", "Odisha"), ("Pimpri", "Maharashtra")}  # wrong population, or a second entry
# GeoNames places these in the wrong spelling only under another name.
EXTRA = [["Greater Noida", "Uttar Pradesh", "Gautam Buddha Nagar", "", 100000],
         ["Navi Mumbai", "Maharashtra", "Thane", "New Bombay", 1100000]]
MIN_POPULATION = 5000
SECTIONS = {"PPLX", "PPLQ", "PPLH", "PPLW"}  # a part of a city, or an abandoned place


def key(s):
    s = unicodedata.normalize("NFKD", s).encode("ascii", "ignore").decode().lower()
    return re.sub(r"[^a-z]", "", s)


def main():
    cities_path, admin2_path, pins_path, out_path = sys.argv[1:5]
    pins = json.load(open(pins_path, encoding="utf-8"))["states"]
    admin2 = {}
    for line in open(admin2_path, encoding="utf-8"):
        code, _, ascii_name, _ = line.rstrip("\n").split("\t")
        if code.startswith("IN."):
            admin2[code[3:]] = re.sub(r"^District\s+|\s+(District|Division)$", "", ascii_name)

    def district(state, raw, city):
        known = {key(d): d for d in pins.get(state, {})}
        raw = DISTRICTS.get(raw, raw)
        if state == "Delhi":
            raw = re.sub(r" Delhi$", "", raw) if raw != "New Delhi" else raw
        for want in (raw, city):
            if want and key(want) in known:
                return known[key(want)]
        near = difflib.get_close_matches(key(raw), list(known), n=1, cutoff=0.8) if raw else []
        return known[near[0]] if near else raw

    rows = []
    for line in open(cities_path, encoding="utf-8"):
        f = line.rstrip("\n").split("\t")
        if f[8] != "IN" or f[10] not in STATES or f[7] in SECTIONS:
            continue
        population = int(f[14] or 0)
        if population < MIN_POPULATION and not f[7].startswith(("PPLA", "PPLC")):
            continue
        if (f[2].strip(), STATES[f[10]]) in NOT_A_CITY:
            continue
        rows.append([f[2].strip(), STATES[f[10]], admin2.get(f[10] + "." + f[11], ""), f[3].split(","), population])

    for (name, state), old in RENAMED.items():
        want = {key(name)} | {key(o) for o in old}
        hits = [r for r in rows if r[1] == state and key(r[0]) in want]
        if not hits:  # only under another spelling
            hits = [r for r in rows if r[1] == state and key(name) in {key(a) for a in r[3]}]
        if not hits:
            print("not in the source:", name, state)
            rows.append([name, state, name, [], 50000])
            hits = rows[-1:]
        best = max(hits, key=lambda r: r[4])
        if key(best[0]) != key(name):
            old = old + [best[0]]
        best[0], best[3] = name, old + ["="]
    rows += [[n, s, d, [a, "="] if a else ["="], p] for n, s, d, a, p in EXTRA if not any(r[0] == n and r[1] == s for r in rows)]

    best = {}
    for name, state, dist, other, population in rows:
        curated = other[-1:] == ["="]
        if curated:
            names = other[:-1]
        else:
            # A spelling people may type: plain letters, near the name itself.
            names = [a.strip() for a in other if re.fullmatch(r"[A-Z][A-Za-z ]{3,29}", a.strip())]
            names = [a for a in names if key(a)[:2] == key(name)[:2] and difflib.SequenceMatcher(None, key(a), key(name)).ratio() >= 0.8]
            names = names[:2 if population >= 100000 else 1]
        seen, kept = {key(name)}, []
        for a in names:
            if key(a) not in seen:
                seen.add(key(a))
                kept.append(a)
        row = [name, state, district(state, dist, name), ",".join(kept), population]
        k = (key(name), state, key(row[2]))
        if k not in best or best[k][4] < population:
            best[k] = row
    out = sorted(best.values(), key=lambda r: (-r[4], r[0], r[1], r[2]))
    matched = sum(1 for r in out if r[2] in pins.get(r[1], {}))
    print(len(out), "cities;", matched, "with a district the PIN list knows")
    with open(out_path, "w", encoding="utf-8", newline="\n") as fh:
        fh.write('{"source":"GeoNames cities500 (geonames.org), CC BY 4.0. Generated by scripts/gen_cities.py; do not edit by hand.","cities":[\n')
        fh.write(",\n".join(json.dumps(r[:4], ensure_ascii=False, separators=(",", ":")) for r in out))
        fh.write("\n]}\n")


main()
