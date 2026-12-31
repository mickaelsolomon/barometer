import subprocess, os, urllib.request, gzip, time, json
H = os.path.dirname(os.path.abspath(__file__)); O = os.path.join(H, "out", "deck"); os.makedirs(O, exist_ok=True)
os.chdir(os.path.join(H, "deck3")); subprocess.run(["go", "run", "main.go"])
U = "https://fred.stlouisfed.org/graph/fredgraph.csv?id=DGS10,DGS2,BAMLH0A0HYM2&cosd=2026-06-01"
for n, a in (("curl own name", []), ("curl quarterdeck", ["-A", "Mozilla/5.0 (compatible; Quarterdeck/1.0)"]), ("curl h1", ["--http1.1"])):
    t = time.time(); r = subprocess.run(["curl", "-sS", "-m", "14", *a, "-w", "\n%{http_code} %{http_version}", U], capture_output=True); print(n, r.returncode, len(r.stdout), r.stdout[-8:], r.stdout[:50], r.stderr[:120], round(time.time() - t, 1))
def get(id, u, ua="Mozilla/5.0 (compatible; Quarterdeck/1.0)", body=None, to=25, mx=3000000):
    t = time.time(); h = {"User-Agent": ua, "Accept": "*/*"}
    if body: h["Content-Type"] = "application/json"
    try: r = urllib.request.urlopen(urllib.request.Request(u, data=body, headers=h), timeout=to); c, b = r.status, r.read()
    except urllib.error.HTTPError as e: c, b = e.code, e.read()
    except Exception as e: c, b = 0, repr(e).encode()
    if b[:2] == b"\x1f\x8b": b = gzip.decompress(b)
    print(id, c, len(b), round(time.time() - t, 1), b[:60]); open(os.path.join(O, id + ".gz"), "wb").write(gzip.compress(b[:mx]))
F = "https://fred.stlouisfed.org/"
get("fred1", F + "graph/fredgraph.csv?id=DGS10,DGS2,T10Y2Y,BAMLH0A0HYM2&cosd=2026-01-01"); get("fred5", F + "graph/fredgraph.csv?id=CPIAUCSL,UNRATE,GDPNOW,WALCL&cosd=2025-01-01"); get("fred_s", F + "searchresults/?st=copper+price"); get("fred_c", F + "releases/calendar?ve=2027-01-09&view=week&vs=2027-01-04"); get("fred_w", F + "graph/fredgraph.csv?id=WCESTUS1")
get("eia_w", "https://ir.eia.gov/wpsr/table1.csv"); get("aw", "https://api.awattar.de/v1/marketdata"); get("ech", "https://api.energy-charts.info/price?bzn=FR", to=40)
get("bls", "https://api.bls.gov/publicAPI/v2/timeseries/data/", body=json.dumps({"seriesid": ["CUUR0000SA0", "LNS14000000", "CES0000000001"], "startyear": "2024", "endyear": "2026"}).encode())
get("bis1", "https://stats.bis.org/api/v1/data/WS_CBPOL/M.US+XM+GB+JP+CH/all?lastNObservations=3&format=csv"); get("fed_h15", "https://www.federalreserve.gov/datadownload/Output.aspx?rel=H15&series=bf17364827e38702b42a58cf8eaa3f78&lastobs=30&from=&to=&filetype=csv&label=include&layout=seriescolumn&type=package"); get("boc", "https://www.bankofcanada.ca/valet/observations/V39079/csv?recent=5")
