package main

import (
	"html/template"
	"net/http"
	"database/sql"
	"strconv"

	_ "modernc.org/sqlite"
)

type Catch struct {
	ID       int
	Species  string
	Length   string
	Weight   string
	Location string
}

type Gear struct {
	ID    int
	Model string
	Type  string
}

func init() {
	template.Must(
		templates.ParseGlob("templates/partials/*.html"),
	)
}

var templates = template.Must(
	template.ParseGlob("templates/*.html"),
)

func initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "fisher.db")
	if err != nil {
		return nil, err
	}

	createCatchesTable := `
	CREATE TABLE IF NOT EXISTS catches (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		species TEXT,
		length TEXT,
		weight TEXT,
		location TEXT
	);`
	if _, err := db.Exec(createCatchesTable); err != nil {
		return nil, err
	}

	createGearTable := `
	CREATE TABLE IF NOT EXISTS gear (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		model TEXT,
		type TEXT
	);`
	if _, err := db.Exec(createGearTable); err != nil {
		return nil, err
	}
	return db, nil
}

func getCatches(db *sql.DB) ([]Catch, error) {
	rows, err := db.Query("SELECT id, species, length, weight, location FROM catches ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var catches []Catch
	for rows.Next() {
		var c Catch
		if err := rows.Scan(&c.ID, &c.Species, &c.Length, &c.Weight, &c.Location); err != nil {
			return nil, err
		}
		catches = append(catches, c)
	}
	return catches, nil
}

func getGear(db *sql.DB) ([]Gear, error) {
	rows, err := db.Query("SELECT id, model, type FROM gear")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var gearList []Gear
	for rows.Next() {
		var g Gear
		if err := rows.Scan(&g.ID, &g.Model, &g.Type); err != nil {
			return nil, err
		}
		gearList = append(gearList, g)
	}
	return gearList, nil
}

func addCatch(db *sql.DB, catch Catch) error {
	_, err := db.Exec(
		"INSERT INTO catches (species, length, weight, location) VALUES (?, ?, ?, ?)",
		catch.Species, catch.Length, catch.Weight, catch.Location,
	)
	return err
}

func deleteCatch(db *sql.DB, id string) error {
	catchID, err := strconv.Atoi(id)
	if err != nil {
		return err
	}
	_, err = db.Exec("DELETE FROM catches WHERE id = ?", catchID)
	return err
}	

func addGear(db *sql.DB, gear Gear) error {
	_, err := db.Exec(
		"INSERT INTO gear (model, type) VALUES (?, ?)",
		gear.Model, gear.Type,
	)
	return err
}

func deleteGear(db *sql.DB, id string) error {
	gearID, err := strconv.Atoi(id)
	if err != nil {
		return err
	}
	_, err = db.Exec("DELETE FROM gear WHERE id = ?", gearID)
	return err
}	

func home(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "layout.html", nil)
}

func catchlog(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		catches, err := getCatches(db)
		if err != nil {
			http.Error(w, "Error fetching catches", http.StatusInternalServerError)
			return
		}
		templates.ExecuteTemplate(w, "catchlog.html", catches)
	}
}

func gearlist(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		gear, err := getGear(db)
		if err != nil {
			http.Error(w, "Error fetching gear", http.StatusInternalServerError)
			return
		}
		templates.ExecuteTemplate(w, "gearlist.html", gear)
	}
}

func weather(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "weather.html", nil)
}

func main() {
	db, err := initDB()
	if err != nil {
		panic(err)
	}
	defer db.Close()

	http.HandleFunc("/", home)
	http.HandleFunc("/catchlog", catchlog(db))
	http.HandleFunc("/gearlist", gearlist(db))
	http.HandleFunc("/weather", weather)

	http.HandleFunc("/add-gear", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			model := r.FormValue("model")
			gearType := r.FormValue("type")
			newGear := Gear{Model: model, Type: gearType}
			if err := addGear(db, newGear); err != nil {
				http.Error(w, "Error adding gear", http.StatusInternalServerError)
				return
			}
			// Return the updated gear list
			gearList, err := getGear(db)
			if err != nil {
				http.Error(w, "Error fetching gear", http.StatusInternalServerError)
				return
			}
			templates.ExecuteTemplate(w, "gearlist.html", gearList)
		}
	})

	http.HandleFunc("/add-catch", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			species := r.FormValue("species")
			length := r.FormValue("length")
			weight := r.FormValue("weight")
			location := r.FormValue("location")
			newCatch := Catch{Species: species, Length: length, Weight: weight, Location: location}
			if err := addCatch(db, newCatch); err != nil {
				http.Error(w, "Error adding catch", http.StatusInternalServerError)
				return
			}
			// Return the updated catchlog
			catches, err := getCatches(db)
			if err != nil {
				http.Error(w, "Error fetching catches", http.StatusInternalServerError)
				return
			}
			templates.ExecuteTemplate(w, "catchlog.html", catches)
		}
	})

	http.HandleFunc("/delete-catch", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			id := r.FormValue("id")
			if err := deleteCatch(db, id); err != nil {
				http.Error(w, "Error deleting catch", http.StatusInternalServerError)
				return
			}
			// Return the updated catchlog
			catches, err := getCatches(db)
			if err != nil {
				http.Error(w, "Error fetching catches", http.StatusInternalServerError)
				return
			}
			templates.ExecuteTemplate(w, "catchlog.html", catches)
		}
	})

	http.HandleFunc("/delete-gear", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			id := r.FormValue("id")
			if err := deleteGear(db, id); err != nil {
				http.Error(w, "Error deleting gear", http.StatusInternalServerError)
				return
			}
			// Return the updated gear list
			gearList, err := getGear(db)
			if err != nil {
				http.Error(w, "Error fetching gear", http.StatusInternalServerError)
				return
			}
			templates.ExecuteTemplate(w, "gearlist.html", gearList)
		}
	})
	http.ListenAndServe(":8080", nil)
}