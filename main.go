package main

import (
	"database/sql"
	"log"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

type Medicine struct {
	MedicineID  int
	Name        string
	Form        string
	Dosage      string
	Price       int
	Description string
	ExpiryDate  string
	ManufName   string
}

type CartItem struct {
	MedicineID int
	Name       string
	Form       string
	Dosage     string
	Price      int
	Quantity   int
	Total      int
}

type Category struct {
	Name  string
	Count int
}

var MedicineInfo = map[string]struct {
	Description string
	Price       int
	ExpiryDate  string
}{
	"Цитрамон П":            {"Эффективное жаропонижающее и обезболивающее средство. Помогает при головной боли, повышенной температуре и зубной боли.", 120, "2027-10-01"},
	"Нурофен":               {"Популярное противовоспалительное средство. Снимает боль, жар и воспаление. Применяется при простуде и невралгии.", 350, "2028-05-20"},
	"Панадол":               {"Детское и взрослое жаропонижающее. Бережно снижает температуру, не раздражая желудок.", 150, "2027-11-15"},
	"Супрастин":             {"Противоаллергический препарат. Устраняет симптомы аллергии: зуд, сыпь, слезотечение, снимает отек.", 180, "2028-01-10"},
	"Лоратадин":             {"Антигистаминное средство длительного действия. Применяется при крапивнице и сезонном аллергическом рините.", 140, "2027-09-30"},
	"Но-Шпа":                {"Спазмолитик. Эффективно снимает спазмы гладкой мускулатуры (желудка, кишечника), устраняет боль.", 280, "2028-03-22"},
	"Валидол":               {"Успокаивающее и сосудорасширяющее средство. Применяется при неврозах, бессоннице и легких формах стенокардии.", 60, "2027-12-01"},
	"Арбидол":               {"Противовирусный препарат. Применяется для лечения и профилактики гриппа и ОРВИ у взрослых и детей.", 520, "2027-08-15"},
	"Анальгин":              {"Комбинированное обезболивающее и жаропонижающее средство. Помогает при болях различного происхождения.", 210, "2028-02-10"},
	"Активированный уголь":  {"Природный сорбент. Выводит токсины из организма, применяется при отравлениях и кишечных расстройствах.", 45, "2028-06-01"},
	"Мезим":                 {"Ферментный препарат. Улучшает пищеварение, помогает при вздутии живота и тяжести после еды.", 310, "2027-10-20"},
	"Глицин":                {"Препарат для улучшения мозгового кровообращения и снятия стресса. Мягкое успокаивающее действие.", 85, "2028-04-11"},
	"Аспирин":               {"Ацетилсалициловая кислота. Разжижает кровь, применяется для профилактики тромбозов.", 95, "2027-06-15"},
	"Ренни":                 {"Антацидный препарат. Быстро нейтрализует кислоту в желудке, избавляет от изжоги.", 240, "2028-01-20"},
	"Фестал":                {"Пищеварительный фермент. Помогает переваривать тяжелую пищу.", 260, "2027-11-05"},
	"Амоксициллин":          {"Антибиотик широкого спектра действия. Применяется для лечения бактериальных инфекций дыхательных путей.", 450, "2027-06-30"},
	"Аскорбинка":            {"Витаминный комплекс. Укрепляет иммунитет, повышает сопротивляемость организма вирусам и инфекциям.", 250, "2028-01-15"},
	"Омез":                  {"Препарат для лечения заболеваний желудочно-кишечного тракта. Снижает кислотность, защищает слизистую.", 320, "2027-07-10"},
	"Кагоцел":               {"Противовирусное средство. Индуцирует выработку интерферона в организме.", 390, "2027-12-01"},
	"Ингавирин":             {"Противовирусный препарат нового поколения. Сокращает длительность болезни.", 580, "2028-02-25"},
	"Корвалол":              {"Успокаивающее и спазмолитическое средство. Применяется при повышенной возбудимости, бессоннице и тахикардии.", 220, "2027-05-15"},
	"Гексорал":              {"Антисептический раствор для полоскания горла и полости рта. Помогает при ангине, стоматите и фарингите.", 480, "2027-09-12"},
	"Мирамистин":            {"Современный антисептик широкого спектра действия. Не вызывает привыкания, безопасен для слизистых.", 550, "2028-08-01"},
	"Смекта":                {"Противодиарейное средство. Адсорбирует токсины и газы, применяется при расстройствах желудка.", 190, "2027-10-10"},
	"Регидрон":              {"Регидратационный раствор. Восстанавливает водно-солевой баланс при обезвоживании.", 210, "2028-03-05"},
	"Доктор Мом":            {"Растительный препарат для наружного применения. Облегчает дыхание, снимает воспаление и жжение при простуде.", 190, "2027-11-20"},
	"Пантенол":              {"Заживляющая мазь. Ускоряет регенерацию кожи, помогает при ожогах, обморожениях и сухости.", 410, "2028-10-05"},
	"Левомеколь":            {"Комбинированная антибактериальная мазь. Применяется для заживления ран, гнойных воспалений и ожогов.", 280, "2027-04-30"},
	"Термопсол":             {"Мазь с согревающим эффектом. Применяется при растяжениях и мышечных болях.", 160, "2028-05-15"},
}

func getMedicineDetails(name string) (string, int, string) {
	for dbName, info := range MedicineInfo {
		if name == dbName {
			return info.Description, info.Price, info.ExpiryDate
		}
	}
	for dbName, info := range MedicineInfo {
		if len(dbName) > 3 && len(name) >= len(dbName) && name[:len(dbName)] == dbName {
			return info.Description, info.Price, info.ExpiryDate
		}
	}
	return "Описание отсутствует", 0, "2027-01-01"
}

var (
	carts   = make(map[string]map[int]int)
	cartsMu sync.Mutex
)

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("sqlite", "./db/apteka.db")
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer db.Close()

	r := gin.Default()
	r.LoadHTMLGlob("templates/*")

	r.GET("/", showHome)
	r.GET("/catalog", showCategories)
	r.GET("/catalog/:category", showCatalog)
	r.GET("/cart", showCart)
	r.POST("/cart/add/:id", addToCart)
	r.POST("/cart/remove/:id", removeFromCart)
	r.POST("/cart/checkout", checkout)

	log.Println("Магазин аптеки запущен на http://localhost:8080")
	r.Run(":8080")
}

func getSession(c *gin.Context) string {
	session, err := c.Cookie("apteka_session")
	if err != nil || session == "" {
		session = uuid.New().String()
		c.SetCookie("apteka_session", session, 86400*7, "/", "", false, true)
	}
	return session
}

func getCart(session string) map[int]int {
	cartsMu.Lock()
	defer cartsMu.Unlock()
	if carts[session] == nil {
		carts[session] = make(map[int]int)
	}
	return carts[session]
}

func getCartCount(session string) int {
	cartsMu.Lock()
	defer cartsMu.Unlock()
	count := 0
	for _, qty := range carts[session] {
		count += qty
	}
	return count
}

func showHome(c *gin.Context) {
	session := getSession(c)
	c.HTML(200, "home.html", gin.H{"cartCount": getCartCount(session)})
}

func showCategories(c *gin.Context) {
	session := getSession(c)

	rows, err := db.Query("SELECT Form, COUNT(*) FROM Medicine GROUP BY Form")
	if err != nil {
		c.String(500, "Ошибка БД: "+err.Error())
		return
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var cat Category
		rows.Scan(&cat.Name, &cat.Count)
		categories = append(categories, cat)
	}

	c.HTML(200, "categories.html", gin.H{
		"categories": categories,
		"cartCount":  getCartCount(session),
	})
}

func showCatalog(c *gin.Context) {
	session := getSession(c)
	category := c.Param("category")

	rows, err := db.Query(`
		SELECT M.MedicineID, M.Name, M.Form, M.Dosage, M.Price, M.Description, M.ExpiryDate, P.Name 
		FROM Medicine M 
		JOIN Manufacturer P ON M.ManufacturerID = P.ManufacturerID 
		WHERE M.Form = ?
		ORDER BY M.Name`, category)
	if err != nil {
		c.String(500, "Ошибка БД: "+err.Error())
		return
	}
	defer rows.Close()

	var meds []Medicine
	for rows.Next() {
		var m Medicine
		var desc sql.NullString
		rows.Scan(&m.MedicineID, &m.Name, &m.Form, &m.Dosage, &m.Price, &desc, &m.ExpiryDate, &m.ManufName)

		richDesc, richPrice, richExpiry := getMedicineDetails(m.Name)

		if richDesc != "Описание отсутствует" {
			m.Description = richDesc
			m.Price = richPrice
			m.ExpiryDate = richExpiry
		} else {
			if desc.Valid && desc.String != "" {
				m.Description = desc.String
			} else {
				m.Description = "Описание отсутствует"
			}
		}

		meds = append(meds, m)
	}

	c.HTML(200, "catalog.html", gin.H{
		"medicines": meds,
		"category":  category,
		"cartCount": getCartCount(session),
	})
}

func showCart(c *gin.Context) {
	session := getSession(c)
	cart := getCart(session)

	if len(cart) == 0 {
		c.HTML(200, "cart.html", gin.H{"items": []CartItem{}, "total": 0, "cartCount": 0})
		return
	}

	ids := ""
	for id := range cart {
		if ids != "" {
			ids += ","
		}
		ids += strconv.Itoa(id)
	}

	query := `SELECT MedicineID, Name, Form, Dosage, Price FROM Medicine WHERE MedicineID IN (` + ids + `)`
	rows, _ := db.Query(query)
	defer rows.Close()

	var items []CartItem
	var total int
	for rows.Next() {
		var it CartItem
		rows.Scan(&it.MedicineID, &it.Name, &it.Form, &it.Dosage, &it.Price)
		
		_, richPrice, _ := getMedicineDetails(it.Name)
		if richPrice > 0 {
			it.Price = richPrice
		}

		it.Quantity = cart[it.MedicineID]
		it.Total = it.Quantity * it.Price
		total += it.Total
		items = append(items, it)
	}

	c.HTML(200, "cart.html", gin.H{
		"items":     items,
		"total":     total,
		"cartCount": getCartCount(session),
	})
}

func addToCart(c *gin.Context) {
	session := getSession(c)
	medID, _ := strconv.Atoi(c.Param("id"))

	var exists int
	db.QueryRow("SELECT COUNT(*) FROM Medicine WHERE MedicineID = ?", medID).Scan(&exists)
	if exists == 0 {
		c.Redirect(302, "/catalog")
		return
	}

	cartsMu.Lock()
	if carts[session] == nil {
		carts[session] = make(map[int]int)
	}
	carts[session][medID]++
	cartsMu.Unlock()

	c.Redirect(302, "/catalog")
}

func removeFromCart(c *gin.Context) {
	session := getSession(c)
	medID, _ := strconv.Atoi(c.Param("id"))

	cartsMu.Lock()
	if carts[session] != nil {
		delete(carts[session], medID)
	}
	cartsMu.Unlock()

	c.Redirect(302, "/cart")
}

func checkout(c *gin.Context) {
	session := getSession(c)
	cart := getCart(session)

	if len(cart) == 0 {
		c.String(400, "Корзина пуста")
		return
	}

	name := c.PostForm("name")
	phone := c.PostForm("phone")
	address := c.PostForm("address")

	cartsMu.Lock()
	delete(carts, session)
	cartsMu.Unlock()

	c.HTML(200, "success.html", gin.H{
		"name":    name,
		"phone":   phone,
		"address": address,
	})
}