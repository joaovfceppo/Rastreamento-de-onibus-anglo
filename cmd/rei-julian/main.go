package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"sync"
	"time"
)

const earthRadiusMeters = 6371000.0

type Stop struct {
	Name      string  `json:"name"`
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
	OffsetSec int     `json:"offset_sec"`
}

type Trip struct {
	ID            string `json:"id"`
	DepartureTime string `json:"departure_time"`
	ArrivalTime   string `json:"arrival_time"`
	Line          string `json:"line"`
	Direction     string `json:"direction"`
}

type Waypoint struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type SegmentRoute struct {
	Waypoints     []Waypoint
	TotalDistance float64
}

type Position struct {
	TripID       string    `json:"trip_id"`
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	Timestamp    time.Time `json:"timestamp"`
	CurrentStop  int       `json:"current_stop"`
	NextStopName string    `json:"next_stop_name"`
	ETASeconds   int       `json:"eta_seconds"`
	Progress     float64   `json:"progress"`
	Active       bool      `json:"active"`
	Status       string    `json:"status"`
	Direction    string    `json:"direction"`
}

type RouteInfo struct {
	// Anglo IDA
	Stops     []Stop       `json:"stops"`
	Trips     []Trip       `json:"trips"`
	Waypoints [][]Waypoint `json:"waypoints"`
	// Anglo VOLTA
	AngloVoltaStops     []Stop       `json:"anglo_volta_stops"`
	AngloVoltaTrips     []Trip       `json:"anglo_volta_trips"`
	AngloVoltaWaypoints [][]Waypoint `json:"anglo_volta_waypoints"`
	// Balsa/Anglo IDA
	BalsaAngloIdaStops     []Stop       `json:"balsa_anglo_ida_stops"`
	BalsaAngloIdaTrips     []Trip       `json:"balsa_anglo_ida_trips"`
	BalsaAngloIdaWaypoints [][]Waypoint `json:"balsa_anglo_ida_waypoints"`
	// Balsa/Anglo VOLTA
	BalsaAngloVoltaStops     []Stop       `json:"balsa_anglo_volta_stops"`
	BalsaAngloVoltaTrips     []Trip       `json:"balsa_anglo_volta_trips"`
	BalsaAngloVoltaWaypoints [][]Waypoint `json:"balsa_anglo_volta_waypoints"`
}

// ── ANGLO IDA (Centro → Anglo) ──

var angloIdaStops = []Stop{
	{"Gen. Osório, 51", -31.770952308774174, -52.34471310652622, 0},
	{"Gen. Osório, 656", -31.76824372679414, -52.34354827623776, 60},
	{"Gen. Osório, 750", -31.766360642447474, -52.34275750447202, 60},
	{"Gen. Osório, 954", -31.762610097267267, -52.34107669736891, 120},
	{"Avenida Bento Gonçalves, 3864", -31.76043083074351, -52.34099613108957, 180},
	{"Marechal Deodoro, 989", -31.76204951571238, -52.34226146966025, 240},
	{"Marechal Deodoro, 803", -31.76512309968926, -52.3435059174302, 300},
	{"Mal. Deodoro, 760", -31.765801797542007, -52.34374585670077, 360},
	{"Mal. Deodoro, 621", -31.76843963465491, -52.344906993567854, 360},
	{"Andrade Neves, 1553", -31.770233808349396, -52.343161442793246, 420},
	{"Andrade Neves, 1225", -31.77271347138839, -52.34424614273888, 420},
	{"Dom Pedro II, 757-797", -31.773800853754903, -52.34169931047871, 480},
	{"Dom Pedro II, 663", -31.774181853711948, -52.34062977652462, 480},
	{"Almirante Barroso, 1160", -31.775828862423978, -52.339373921389395, 540},
	{"Almirante Barroso, 891", -31.778525464858667, -52.340470215428546, 600},
	{"Benjamin Constant, 1460", -31.77951066574935, -52.340586611323445, 660},
	{"Benjamin Constant, 1291", -31.77979350761713, -52.33943123063981, 720},
	{"Benjamin Constant, 1039", -31.78060653826786, -52.33685172437571, 720},
	{"Benjamin Constant, 870", -31.780972000511582, -52.335594125154266, 780},
	{"Xavier Ferreira, 101", -31.779968787096355, -52.33407220828904, 780},
	{"Xavier Ferreira, 383", -31.779036557866164, -52.333702947041594, 840},
	{"Gomes Carneiro, 501-599", -31.779079425857027, -52.33155554641583, 840},
	{"Gomes Carneiro, 401", -31.779454196694328, -52.33013182681769, 900},
	{"Gomes Carneiro, 214", -31.780154609061917, -52.32804888560441, 900},
	{"Gomes Carneiro, 1", -31.78017535116171, -52.32389221492072, 960},
}

var angloIdaTrips = []Trip{
	{"trip_anglo_ida_0705", "07:05", "07:21", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_0720", "07:20", "07:36", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_0737", "07:37", "07:53", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_0755", "07:55", "08:11", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_0852", "08:52", "09:08", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_0920", "09:20", "09:36", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_1012", "10:12", "10:28", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_1150", "11:50", "12:06", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_1205", "12:05", "12:21", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_1232", "12:32", "12:48", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_1305", "13:05", "13:21", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_1345", "13:45", "14:01", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_1442", "14:42", "14:58", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_1542", "15:42", "15:58", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_1740", "17:40", "17:56", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_1812", "18:12", "18:28", "6493 - ANGLO", "anglo_ida"},
	{"trip_anglo_ida_2220", "22:20", "22:36", "6493 - ANGLO", "anglo_ida"},
}

// ── ANGLO VOLTA (Anglo → Centro) ──

var angloVoltaStops = []Stop{
	{"Gomes Carneiro, 1", -31.780176275860338, -52.32388288753369, 0},
	{"Gomes Carneiro, 176", -31.780200147239196, -52.327665254387355, 0},
	{"Gomes Carneiro, 401", -31.779568984469435, -52.329809570828886, 60},
	{"Gomes Carneiro, 501-599", -31.779075591963200, -52.331547859481866, 120},
	{"Xavier Ferreira, 383", -31.778618487272222, -52.333583723045116, 120},
	{"Xavier Ferreira, 101", -31.779847198348666, -52.334066996095300, 180},
	{"Benjamin Constant, 870", -31.781099741582390, -52.335095052141970, 180},
	{"Benjamin Constant, 1039", -31.780568295195910, -52.336873013267040, 240},
	{"Benjamin Constant, 1291", -31.779796121695340, -52.339435798238206, 240},
	{"Benjamin Constant, 1460", -31.779431976841273, -52.340571328695454, 300},
	{"Alm. Barroso, 891", -31.778545182633437, -52.340456010237950, 300},
	{"Alm. Barroso, 1160", -31.775828013697478, -52.339280086092096, 360},
	{"Coronel Alberto Rosa, 351", -31.775360955964924, -52.338114484987926, 390},
	{"Dom Pedro II, 552-598", -31.774892497746084, -52.338030844796634, 420},
	{"Dom Pedro II, 612", -31.774619218369356, -52.33893648829002, 420},
	{"Dom Pedro II, 702", -31.774049444832100, -52.340759115665300, 480},
	{"Dom Pedro II, 814", -31.773399422871440, -52.342868227623754, 480},
	{"Dom Pedro II, 902", -31.772857881384038, -52.344643209900006, 540},
	{"Gen. Osório, 51", -31.770955642337810, -52.344710880258035, 540},
}

var angloVoltaTrips = []Trip{
	{"trip_anglo_volta_0840", "08:40", "08:49", "6493 - ANGLO", "anglo_volta"},
	{"trip_anglo_volta_1000", "10:00", "10:09", "6493 - ANGLO", "anglo_volta"},
	{"trip_anglo_volta_1135", "11:35", "11:44", "6493 - ANGLO", "anglo_volta"},
	{"trip_anglo_volta_1153", "11:53", "12:02", "6493 - ANGLO", "anglo_volta"},
	{"trip_anglo_volta_1255", "12:55", "13:04", "6493 - ANGLO", "anglo_volta"},
	{"trip_anglo_volta_1335", "13:35", "13:44", "6493 - ANGLO", "anglo_volta"},
	{"trip_anglo_volta_1430", "14:30", "14:39", "6493 - ANGLO", "anglo_volta"},
	{"trip_anglo_volta_1530", "15:30", "15:39", "6493 - ANGLO", "anglo_volta"},
	{"trip_anglo_volta_1725", "17:25", "17:34", "6493 - ANGLO", "anglo_volta"},
	{"trip_anglo_volta_1800", "18:00", "18:09", "6493 - ANGLO", "anglo_volta"},
	{"trip_anglo_volta_1845", "18:45", "18:54", "6493 - ANGLO", "anglo_volta"},
	{"trip_anglo_volta_2210", "22:10", "22:19", "6493 - ANGLO", "anglo_volta"},
}

// ── BALSA/ANGLO IDA (Centro → Anglo, via Balsa) ──

var balsaAngloIdaStops = []Stop{
	{"Gen. Osório, 51", -31.770951638674646, -52.34471108172392, 0},
	{"Gen. Osório, 656", -31.768243509341513, -52.34354979838911, 0},
	{"Gen. Osório, 750", -31.766366459396558, -52.34276857326730, 60},
	{"Gen. Osório, 954a", -31.762600123011474, -52.34114462169000, 120},
	{"Avenida Bento Gonçalves, 3864", -31.760440377563350, -52.34100094753167, 180},
	{"Mal. Deodoro, 989", -31.762049274991746, -52.34223303167420, 240},
	{"Marechal Deodoro, 803", -31.765119088929655, -52.34351123503132, 300},
	{"Mal. Deodoro, 621", -31.768440975838917, -52.34488882361141, 360},
	{"Andrade Neves, 1553", -31.770228409533686, -52.34316613479826, 420},
	{"Andrade Neves, 1225", -31.772714450142633, -52.34423410341236, 420},
	{"Andrade Neves, 835", -31.775685946049980, -52.34545368647668, 480},
	{"Gen. Osório, 208", -31.777130802772252, -52.34724944292410, 540},
	{"Benjamin Constant, 1942", -31.777925543876414, -52.34567086330529, 600},
	{"Benjamin Constant, 1776", -31.778466254079923, -52.34391572007102, 600},
	{"Benjamin Constant, 1600", -31.779052882354062, -52.34198134652279, 660},
	{"Benjamin Constant, 1460", -31.779467755547326, -52.34056984683716, 660},
	{"Benjamin Constant, 1291", -31.779800969357808, -52.33942920795296, 720},
	{"Benjamin Constant, 1039", -31.780610254511423, -52.33684482751615, 720},
	{"Xavier Ferreira, 101", -31.779969535623500, -52.33406868379849, 780},
	{"Xavier Ferreira, 383", -31.778611528422353, -52.33358093358423, 780},
	{"Gomes Carneiro, 501", -31.779083087825008, -52.33155159693715, 840},
	{"Gomes Carneiro, 401", -31.779494518125160, -52.33013769658137, 840},
	{"Gomes Carneiro, 186", -31.780221434710953, -52.32769353612293, 900},
	{"Três de Maio, 50", -31.779325035704870, -52.32745235185841, 960},
	{"Três de Maio, 257", -31.778345630368385, -52.33063581583059, 1020},
	{"Garibaldi, 630", -31.776694614237872, -52.33090100547920, 1020},
	{"Garibaldi, 735", -31.775433321858320, -52.33044983480449, 1080},
	{"Travessa Um, 1227", -31.775663653197150, -52.32815341888938, 1080},
	{"Tiradentes, 1156", -31.776327315970033, -52.32664760836765, 1140},
	{"Tiradentes, 829", -31.777325899000996, -52.32465513012424, 1200},
	{"Tiradentes, 734", -31.777775246516818, -52.32375024073070, 1200},
	{"Tiradentes, 628", -31.778344282780445, -52.32259171293397, 1200},
	{"Tiradentes, 432", -31.779168671654872, -52.32083984171288, 1260},
	{"Tiradentes, 280", -31.779875911842200, -52.31944551794001, 1260},
	{"Tiradentes, 151", -31.780514997023430, -52.31818255415097, 1260},
	{"Estrada do Engenho, 1152", -31.781051027448175, -52.31973768102724, 1320},
	{"Paulo Guillayn, 243", -31.780004284736727, -52.32185871834232, 1320},
	{"Gomes Carneiro, 1", -31.780018387039195, -52.32399020492953, 1360},
}

var balsaAngloIdaTrips = []Trip{
	{"trip_balsa_ida_0631", "06:31", "06:54", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_0642", "06:42", "07:05", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_0815", "08:15", "08:38", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_0833", "08:33", "08:56", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_0950", "09:50", "10:13", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1045", "10:45", "11:08", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1115", "11:15", "11:38", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1217", "12:17", "12:40", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1245", "12:45", "13:08", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1322", "13:22", "13:45", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1420", "14:20", "14:43", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1520", "15:20", "15:43", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1620", "16:20", "16:43", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1650", "16:50", "17:13", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1715", "17:15", "17:38", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1757", "17:57", "18:20", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1835", "18:35", "18:58", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1900", "19:00", "19:23", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1915", "19:15", "19:38", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_1950", "19:50", "20:13", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_2020", "20:20", "20:43", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_2050", "20:50", "21:13", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_2120", "21:20", "21:43", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
	{"trip_balsa_ida_2145", "21:45", "22:08", "6191 - BALSA/ANGLO", "balsa_anglo_ida"},
}

// ── BALSA/ANGLO VOLTA (Anglo → Centro, via Balsa) ──

var balsaAngloVoltaStops = []Stop{
	{"Gomes Carneiro, 1", -31.780176275860338, -52.32388288753369, 0},
	{"Paulo Guillayn, 243", -31.780023663455793, -52.32188119054220, 0},
	{"Estrada do Engenho, 1152", -31.781149198580827, -52.31995189792828, 60},
	{"Tiradentes, 151", -31.780530951377862, -52.31817389686782, 60},
	{"Tiradentes, 280", -31.779871734856123, -52.31944232932465, 120},
	{"Tiradentes, 432", -31.779165564365780, -52.32083925286254, 120},
	{"Tiradentes, 628", -31.777852928723558, -52.32351280388689, 180},
	{"Tiradentes, 734", -31.777849485169410, -52.32350430702936, 180},
	{"Tiradentes, 829", -31.777388032156004, -52.32444864086315, 180},
	{"Tiradentes, 1156", -31.776289814071690, -52.32663918751710, 240},
	{"Travessa Um, 1227", -31.775623861061064, -52.32816459720375, 300},
	{"Garibaldi, 735", -31.775434801935596, -52.33044751536638, 360},
	{"Três de Maio, 257", -31.778347530069790, -52.33064164498748, 420},
	{"Três de Maio, 50", -31.779334130925136, -52.32744602408788, 480},
	{"Siveira Calheca, 5", -31.779859472191305, -52.32635162452910, 480},
	{"Gomes Carneiro, 186", -31.780204482293410, -52.32767814570067, 540},
	{"Gomes Carneiro, 401", -31.779562768602556, -52.32983584664527, 540},
	{"Gomes Carneiro, 501-599", -31.779064372545314, -52.33155140640508, 600},
	{"Xavier Ferreira, 383", -31.778625014848220, -52.33358732498254, 600},
	{"Xavier Ferreira, 101", -31.779859739357770, -52.33406076703594, 660},
	{"Benjamin Constant, 870", -31.781093775405470, -52.33509463931643, 660},
	{"Benjamin Constant, 1039", -31.780566680362547, -52.33687094778858, 720},
	{"Benjamin Constant, 1291", -31.779797609391093, -52.33943312562021, 720},
	{"Benjamin Constant, 1460", -31.779430514484673, -52.34057172334301, 780},
	{"Benjamin Constant, 1600", -31.779085656375795, -52.34178192731461, 780},
	{"Benjamin Constant, 1646", -31.778641867117997, -52.34326373357084, 840},
	{"Benjamin Constant, 1947", -31.778067838193593, -52.34509960769211, 840},
	{"General Osório, 208", -31.777128049608386, -52.34725667365107, 900},
	{"General Osório, 300", -31.774998172305022, -52.34637529562467, 900},
	{"General Osório, 360", -31.774421027788772, -52.34612817283799, 960},
	{"Gen. Osório, 51", -31.770957748086780, -52.34471408126791, 1020},
}

var balsaAngloVoltaTrips = []Trip{
	{"trip_balsa_volta_0627", "06:27", "06:44", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_0650", "06:50", "07:07", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_0703", "07:03", "07:20", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_0717", "07:17", "07:34", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_0735", "07:35", "07:52", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_0755", "07:55", "08:12", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_0817", "08:17", "08:34", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_0900", "09:00", "09:17", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_0930", "09:30", "09:47", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_1030", "10:30", "10:47", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_1100", "11:00", "11:17", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_1205", "12:05", "12:22", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_1230", "12:30", "12:47", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_1305", "13:05", "13:22", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_1400", "14:00", "14:17", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_1500", "15:00", "15:17", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_1600", "16:00", "16:17", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_1630", "16:30", "16:47", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_1657", "16:57", "17:14", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_1737", "17:37", "17:54", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_1820", "18:20", "18:37", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_1900", "19:00", "19:17", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_1930", "19:30", "19:47", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_2005", "20:05", "20:22", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_2035", "20:35", "20:52", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_2105", "21:05", "21:22", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
	{"trip_balsa_volta_2130", "21:30", "21:47", "6191 - BALSA/ANGLO", "balsa_anglo_volta"},
}

// ── OSRM ──

type osrmResponse struct {
	Code   string `json:"code"`
	Routes []struct {
		Geometry struct {
			Coordinates [][]float64 `json:"coordinates"`
		} `json:"geometry"`
		Distance float64 `json:"distance"`
	} `json:"routes"`
}

func fetchSegmentRoute(from, to Stop) (SegmentRoute, error) {
	url := fmt.Sprintf(
		"http://router.project-osrm.org/route/v1/driving/%.8f,%.8f;%.8f,%.8f?geometries=geojson&overview=full",
		from.Lon, from.Lat, to.Lon, to.Lat,
	)
	resp, err := http.Get(url)
	if err != nil {
		return SegmentRoute{}, fmt.Errorf("erro OSRM: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return SegmentRoute{}, fmt.Errorf("erro leitura: %w", err)
	}
	var osrm osrmResponse
	if err := json.Unmarshal(body, &osrm); err != nil {
		return SegmentRoute{}, fmt.Errorf("erro parse: %w", err)
	}
	if osrm.Code != "Ok" || len(osrm.Routes) == 0 {
		return SegmentRoute{}, fmt.Errorf("OSRM code: %s", osrm.Code)
	}
	coords := osrm.Routes[0].Geometry.Coordinates
	waypoints := make([]Waypoint, len(coords))
	for i, c := range coords {
		waypoints[i] = Waypoint{Lat: c[1], Lon: c[0]}
	}
	return SegmentRoute{Waypoints: waypoints, TotalDistance: osrm.Routes[0].Distance}, nil
}

func buildFullRoute(stops []Stop, label string) []SegmentRoute {
	segments := make([]SegmentRoute, len(stops)-1)
	for i := 0; i < len(stops)-1; i++ {
		seg, err := fetchSegmentRoute(stops[i], stops[i+1])
		if err != nil {
			log.Printf("[%s] OSRM falhou %d→%d: %v — fallback linha reta", label, i, i+1, err)
			dist := haversineMeters(stops[i].Lat, stops[i].Lon, stops[i+1].Lat, stops[i+1].Lon)
			segments[i] = SegmentRoute{
				Waypoints:     []Waypoint{{stops[i].Lat, stops[i].Lon}, {stops[i+1].Lat, stops[i+1].Lon}},
				TotalDistance: dist,
			}
		} else {
			segments[i] = seg
			log.Printf("[%s] OSRM OK %d→%d: %d pts, %.0fm", label, i, i+1, len(seg.Waypoints), seg.TotalDistance)
		}
		time.Sleep(300 * time.Millisecond)
	}
	return segments
}

// ── Interpolação ──

func haversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	return earthRadiusMeters * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func interpolateOnSegment(seg SegmentRoute, frac float64) (lat, lon float64) {
	wp := seg.Waypoints
	if len(wp) == 0 {
		return 0, 0
	}
	if frac <= 0 {
		return wp[0].Lat, wp[0].Lon
	}
	if frac >= 1 {
		return wp[len(wp)-1].Lat, wp[len(wp)-1].Lon
	}
	dists := make([]float64, len(wp)-1)
	total := 0.0
	for i := range dists {
		d := haversineMeters(wp[i].Lat, wp[i].Lon, wp[i+1].Lat, wp[i+1].Lon)
		dists[i] = d
		total += d
	}
	target := frac * total
	acc := 0.0
	for i, d := range dists {
		if acc+d >= target {
			f := (target - acc) / d
			return wp[i].Lat + (wp[i+1].Lat-wp[i].Lat)*f,
				wp[i].Lon + (wp[i+1].Lon-wp[i].Lon)*f
		}
		acc += d
	}
	return wp[len(wp)-1].Lat, wp[len(wp)-1].Lon
}

func parseHHMM(hhmm string) (time.Time, error) {
	now := time.Now()
	return time.ParseInLocation("2006-01-02 15:04",
		fmt.Sprintf("%04d-%02d-%02d %s", now.Year(), int(now.Month()), now.Day(), hhmm),
		now.Location())
}

func recalibrateOffsets(stops []Stop, segments []SegmentRoute) {
	if len(stops) == 0 || len(segments) != len(stops)-1 {
		return
	}
	var totalDist float64
	for _, seg := range segments {
		totalDist += seg.TotalDistance
	}
	if totalDist == 0 {
		return
	}
	totalDuration := float64(stops[len(stops)-1].OffsetSec)
	pauseSec := 3
	if len(stops) <= 2 {
		pauseSec = 0
	}
	totalPauses := len(stops) - 2
	movingTime := totalDuration - float64(totalPauses*pauseSec)
	if movingTime < totalDuration*0.5 {
		pauseSec = int(totalDuration * 0.1 / float64(totalPauses))
		if pauseSec < 1 {
			pauseSec = 1
		}
		movingTime = totalDuration - float64(totalPauses*pauseSec)
	}
	accumulated := 0.0
	stops[0].OffsetSec = 0
	for i := 0; i < len(segments); i++ {
		accumulated += segments[i].TotalDistance
		pausesSoFar := i
		if i == len(segments)-1 {
			pausesSoFar = totalPauses
		}
		arrivalTime := (accumulated/totalDist)*movingTime + float64(pausesSoFar*pauseSec)
		newOffset := int(math.Round(arrivalTime))

		// Evita teletransporte: garante no mínimo 1 segundo a mais que a parada anterior
		if newOffset <= stops[i].OffsetSec {
			newOffset = stops[i].OffsetSec + 1
		}

		stops[i+1].OffsetSec = newOffset
	}
}

func computePosition(trip Trip, stops []Stop, segments []SegmentRoute, now time.Time) Position {
	departure, err := parseHHMM(trip.DepartureTime)
	if err != nil {
		return Position{TripID: trip.ID, Status: "waiting", Active: false, Direction: trip.Direction}
	}
	arrival, _ := parseHHMM(trip.ArrivalTime)
	totalSec := int(arrival.Sub(departure).Seconds())
	elapsed := int(now.Sub(departure).Seconds())

	if elapsed < 0 {
		return Position{
			TripID: trip.ID, Latitude: stops[0].Lat, Longitude: stops[0].Lon,
			Timestamp: now, CurrentStop: 0, NextStopName: stops[1].Name,
			ETASeconds: totalSec + (-elapsed), Progress: 0, Active: false,
			Status: "waiting", Direction: trip.Direction,
		}
	}
	last := stops[len(stops)-1]
	if elapsed >= totalSec {
		return Position{
			TripID: trip.ID, Latitude: last.Lat, Longitude: last.Lon,
			Timestamp: now, CurrentStop: len(stops) - 1,
			ETASeconds: 0, Progress: 1.0, Active: false,
			Status: "arrived", Direction: trip.Direction,
		}
	}

	const pauseSec = 3
	scale := float64(totalSec) / float64(stops[len(stops)-1].OffsetSec)

	getArrival := func(i int) float64 { return float64(stops[i].OffsetSec) * scale }
	getDeparture := func(i int) float64 {
		if i == 0 || i == len(stops)-1 {
			return getArrival(i)
		}
		return getArrival(i) + float64(pauseSec)*scale
	}

	segStart, segEnd, frac := 0, 1, 0.0
	isPaused := false

	for i := 1; i < len(stops)-1; i++ {
		arr := getArrival(i)
		dep := getDeparture(i)
		if float64(elapsed) >= arr && float64(elapsed) < dep {
			segStart, segEnd, frac = i, i+1, 0.0
			isPaused = true
			break
		}
	}

	if !isPaused {
		for i := 0; i < len(stops)-1; i++ {
			dep := getDeparture(i)
			arr := getArrival(i + 1)
			if float64(elapsed) >= dep && float64(elapsed) < arr {
				segStart, segEnd = i, i+1
				if arr > dep {
					frac = (float64(elapsed) - dep) / (arr - dep)
				} else {
					frac = 1.0
				}
				break
			}
			if i == len(stops)-2 {
				segStart, segEnd, frac = i, i+1, 1.0
			}
		}
	}

	status := "running"
	if isPaused {
		status = "stopped"
	}

	var lat, lon float64
	if isPaused {
		lat, lon = stops[segStart].Lat, stops[segStart].Lon
	} else if segStart < len(segments) {
		lat, lon = interpolateOnSegment(segments[segStart], frac)
	} else {
		s, e := stops[segStart], stops[segEnd]
		lat = s.Lat + (e.Lat-s.Lat)*frac
		lon = s.Lon + (e.Lon-s.Lon)*frac
	}

	eta := totalSec - elapsed
	if eta < 0 {
		eta = 0
	}
	return Position{
		TripID: trip.ID, Latitude: lat, Longitude: lon, Timestamp: now,
		CurrentStop: segStart, NextStopName: stops[segEnd].Name,
		ETASeconds: eta, Progress: float64(elapsed) / float64(totalSec),
		Active: true, Status: status, Direction: trip.Direction,
	}
}

// ── Tracker ──

type Tracker struct {
	mu        sync.RWMutex
	positions map[string]Position
	clients   map[chan Position]struct{}
}

func NewTracker() *Tracker {
	return &Tracker{positions: make(map[string]Position), clients: make(map[chan Position]struct{})}
}

func (t *Tracker) GetPositions() map[string]Position {
	t.mu.RLock()
	defer t.mu.RUnlock()
	cp := make(map[string]Position)
	for id, pos := range t.positions {
		cp[id] = pos
	}
	return cp
}

func (t *Tracker) SetPosition(p Position) {
	t.mu.Lock()
	t.positions[p.TripID] = p
	clients := make([]chan Position, 0, len(t.clients))
	for ch := range t.clients {
		clients = append(clients, ch)
	}
	t.mu.Unlock()
	for _, ch := range clients {
		select {
		case ch <- p:
		default:
		}
	}
}

func (t *Tracker) Subscribe() chan Position {
	ch := make(chan Position, 8)
	t.mu.Lock()
	t.clients[ch] = struct{}{}
	t.mu.Unlock()
	return ch
}

func (t *Tracker) Unsubscribe(ch chan Position) {
	t.mu.Lock()
	delete(t.clients, ch)
	t.mu.Unlock()
	close(ch)
}

// ── Handlers ──

var (
	angloIdaWaypoints        [][]Waypoint
	angloVoltaWaypoints      [][]Waypoint
	balsaAngloIdaWaypoints   [][]Waypoint
	balsaAngloVoltaWaypoints [][]Waypoint
)

func positionHandler(tracker *Tracker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(tracker.GetPositions())
	}
}

func sseHandler(tracker *Tracker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming não suportado", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("X-Accel-Buffering", "no")

		ch := tracker.Subscribe()
		defer tracker.Unsubscribe(ch)

		initial := tracker.GetPositions()
		initialJSON, _ := json.Marshal(initial)
		fmt.Fprintf(w, "event: initial\ndata: %s\n\n", initialJSON)
		flusher.Flush()

		ctx := r.Context()
		for {
			select {
			case <-ctx.Done():
				return
			case pos := <-ch:
				payload, _ := json.Marshal(pos)
				fmt.Fprintf(w, "event: update\ndata: %s\n\n", payload)
				flusher.Flush()
			}
		}
	}
}

func routesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(RouteInfo{
		Stops:                    angloIdaStops,
		Trips:                    angloIdaTrips,
		Waypoints:                angloIdaWaypoints,
		AngloVoltaStops:          angloVoltaStops,
		AngloVoltaTrips:          angloVoltaTrips,
		AngloVoltaWaypoints:      angloVoltaWaypoints,
		BalsaAngloIdaStops:       balsaAngloIdaStops,
		BalsaAngloIdaTrips:       balsaAngloIdaTrips,
		BalsaAngloIdaWaypoints:   balsaAngloIdaWaypoints,
		BalsaAngloVoltaStops:     balsaAngloVoltaStops,
		BalsaAngloVoltaTrips:     balsaAngloVoltaTrips,
		BalsaAngloVoltaWaypoints: balsaAngloVoltaWaypoints,
	})
}

func buildAndCalibrate(stops []Stop, label string) ([]SegmentRoute, [][]Waypoint) {
	segments := buildFullRoute(stops, label)
	recalibrateOffsets(stops, segments)
	waypoints := make([][]Waypoint, len(segments))
	for i, seg := range segments {
		waypoints[i] = seg.Waypoints
	}
	return segments, waypoints
}

func main() {
	log.Println("Buscando rotas via OSRM...")

	var idaSeg, voltaSeg, bIdaSeg, bVoltaSeg []SegmentRoute
	idaSeg, angloIdaWaypoints = buildAndCalibrate(angloIdaStops, "ANGLO-IDA")
	voltaSeg, angloVoltaWaypoints = buildAndCalibrate(angloVoltaStops, "ANGLO-VOLTA")
	bIdaSeg, balsaAngloIdaWaypoints = buildAndCalibrate(balsaAngloIdaStops, "BALSA-IDA")
	bVoltaSeg, balsaAngloVoltaWaypoints = buildAndCalibrate(balsaAngloVoltaStops, "BALSA-VOLTA")

	log.Println("Rotas carregadas e tempos recalibrados!")

	tracker := NewTracker()
	for _, trip := range angloIdaTrips {
		go startTripSimulation(tracker, trip, angloIdaStops, idaSeg)
	}
	for _, trip := range angloVoltaTrips {
		go startTripSimulation(tracker, trip, angloVoltaStops, voltaSeg)
	}
	for _, trip := range balsaAngloIdaTrips {
		go startTripSimulation(tracker, trip, balsaAngloIdaStops, bIdaSeg)
	}
	for _, trip := range balsaAngloVoltaTrips {
		go startTripSimulation(tracker, trip, balsaAngloVoltaStops, bVoltaSeg)
	}

	http.HandleFunc("/position", positionHandler(tracker))
	http.HandleFunc("/stream", sseHandler(tracker))
	http.HandleFunc("/routes", routesHandler)
	http.Handle("/", http.FileServer(http.Dir("./web/static")))

	log.Println("Servidor em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func startTripSimulation(tracker *Tracker, trip Trip, stops []Stop, segments []SegmentRoute) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		pos := computePosition(trip, stops, segments, time.Now())
		tracker.SetPosition(pos)
		log.Printf("[%s] status=%s progress=%.1f%% eta=%ds", trip.ID, pos.Status, pos.Progress*100, pos.ETASeconds)
		<-ticker.C
	}
}
