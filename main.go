package main

import (
	"encoding/json"
	"log"
	"math"
	"net/http"
	"strconv"
)

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/submit", submit)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	log.Println("Сервер запущено на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, "templates/home.html")
}

func submit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не дозволено", http.StatusMethodNotAllowed)
		return
	}
	// FormData у fetch() відправляється як multipart/form-data — потрібен ParseMultipartForm
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		if err != http.ErrNotMultipart {
			http.Error(w, "Помилка парсингу форми", http.StatusBadRequest)
			return
		}
		_ = r.ParseForm() // application/x-www-form-urlencoded
	}

	hydrogen, _ := strconv.ParseFloat(r.FormValue("H"), 64)
	carbon, _ := strconv.ParseFloat(r.FormValue("C"), 64)
	sulfur, _ := strconv.ParseFloat(r.FormValue("S"), 64)
	nitrogen, _ := strconv.ParseFloat(r.FormValue("N"), 64)
	oxygen, _ := strconv.ParseFloat(r.FormValue("O"), 64)
	moisture, _ := strconv.ParseFloat(r.FormValue("W"), 64)
	ash, _ := strconv.ParseFloat(r.FormValue("A"), 64)

	componentsList := []float64{hydrogen, carbon, sulfur, nitrogen, oxygen, moisture, ash}

	resultList := []float64{
		koefRawToDry(moisture),
		koefRawToAchFree(moisture, ash),
		lowerHeatRaw(carbon, hydrogen, oxygen, sulfur, moisture),
		lowerHeatDry(carbon, hydrogen, oxygen, sulfur, moisture),
		lowerHeatAchFree(carbon, hydrogen, oxygen, sulfur, moisture, ash),
	}

	dryComponents := componentsToDry(componentsList, moisture)
	achFreeComponents := componentsToAchFree(componentsList, moisture, ash)
	oilRawComponents := componentsOfOilToRaw()

	response := [][]float64{
		resultList,
		dryComponents,
		achFreeComponents,
		oilRawComponents,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// коефіцієнт переходу від робочої до сухої
func koefRawToDry(moisture float64) float64 {
	return round(100/(100-moisture), 2)
}

// коефіцієнт переходу від робочої до горючої
func koefRawToAchFree(moisture, ash float64) float64 {
	return round(100/(100-moisture-ash), 2)
}

// нижча теплота згорання (робоча маса)
func lowerHeatRaw(carbon, hydrogen, oxygen, sulfur, moisture float64) float64 {
	heatRaw := 339*carbon + 1030*hydrogen - 108.8*(oxygen-sulfur) - 25*moisture
	return round(heatRaw/1000, 2)
}

// нижча теплота згорання (суха маса)
func lowerHeatDry(carbon, hydrogen, oxygen, sulfur, moisture float64) float64 {
	heatDry := (lowerHeatRaw(carbon, hydrogen, oxygen, sulfur, moisture) + 0.025*moisture) * (100 / (100 - moisture))
	return round(heatDry, 2)
}

// нижча теплота згорання (горюча маса)
func lowerHeatAchFree(carbon, hydrogen, oxygen, sulfur, moisture, ash float64) float64 {
	heatAchFree := (lowerHeatRaw(carbon, hydrogen, oxygen, sulfur, moisture) + 0.025*moisture) * (100 / (100 - moisture - ash))
	return round(heatAchFree, 2)
}

// склад сухої маси палива
func componentsToDry(componentsList []float64, moisture float64) []float64 {
	k := koefRawToDry(moisture)
	dry := make([]float64, len(componentsList))
	for i, item := range componentsList {
		if item == moisture {
			dry[i] = 0
		} else {
			dry[i] = round(item*k, 2)
		}
	}
	return dry
}

// склад горючої маси палива
func componentsToAchFree(componentsList []float64, moisture, ash float64) []float64 {
	k := koefRawToAchFree(moisture, ash)
	achFree := make([]float64, len(componentsList))
	for i, item := range componentsList {
		if item == moisture || item == ash {
			achFree[i] = 0
		} else {
			achFree[i] = round(item*k, 2)
		}
	}
	return achFree
}

// склад робочої маси мазуту та нижча теплота згорання (порядок: H, C, S, O, V, W, A, Q)
func componentsOfOilToRaw() []float64 {
	oilHeatOfAsh := 40.4
	moisture := 2.0
	ashVal := 0.15
	hydrogen := 11.2
	carbon := 85.5
	sulfur := 2.5
	oxygen := 0.7
	vanadium := 333.3

	hRaw := round(hydrogen*(100-moisture-ashVal)/100, 2)
	cRaw := round(carbon*(100-moisture-ashVal)/100, 2)
	sRaw := round(sulfur*(100-moisture-ashVal)/100, 2)
	oRaw := round(oxygen*(100-moisture-ashVal)/100, 2)
	vRaw := round(vanadium*(100-moisture)/100, 2)
	wRaw := 0.0
	aRaw := round(ashVal*(100-moisture)/100, 2)
	heatOilRaw := oilHeatOfAsh*((100-moisture-ashVal)/100) - 0.025*moisture

	return []float64{hRaw, cRaw, sRaw, oRaw, vRaw, wRaw, aRaw, heatOilRaw}
}

func round(val float64, prec int) float64 {
	ratio := math.Pow(10, float64(prec))
	return math.Round(val*ratio) / ratio
}
