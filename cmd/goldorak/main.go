package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// ============================================================================
// STRUCTURES ET TYPES - Leçon 1
// ============================================================================

// User représente un utilisateur (comme une classe en JS)
type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	// Tags JSON : comme les propriétés en TypeScript
	// `json:"name"` = { name: string } en TypeScript
}

// Analytics représente nos données d'analytics
type Analytics struct {
	PageViews int       `json:"page_views"`
	Country   string    `json:"country"`
	Timestamp time.Time `json:"timestamp"`
}

// ============================================================================
// MÉTHODES ET RECEIVERS - Leçon 2
// ============================================================================

// Méthode avec receiver par valeur (copie)
// En JS : user.getName()
func (u User) GetName() string {
	return u.Name
}

// Méthode avec receiver par pointeur (référence)
// En JS : user.setAge(25) - modifie l'original
func (u *User) SetAge(age int) {
	u.Age = age // Modifie l'original grâce au pointeur
}

// ============================================================================
// INTERFACES ET POLYMORPHISME - Leçon 3
// ============================================================================

// Tracker interface (comme une interface TypeScript)
// En JS/TS : interface Tracker { Track(event: string): void }
type Tracker interface {
	Track(event string) string
}

// GoogleTracker implémente Tracker
type GoogleTracker struct {
	APIKey string
}

func (g GoogleTracker) Track(event string) string {
	return fmt.Sprintf("Google Analytics: %s", event)
}

// GoldorakTracker implémente Tracker
type GoldorakTracker struct {
	Privacy bool
}

func (g GoldorakTracker) Track(event string) string {
	return fmt.Sprintf("Goldorak (RGPD): %s", event)
}

// ============================================================================
// GOROUTINES ET CHANNELS - Leçon 4
// ============================================================================

// Channel pour communiquer entre goroutines
// En JS : comme un EventEmitter ou un MessageChannel
var analyticsChannel = make(chan Analytics, 10)

// ============================================================================
// FONCTIONS UTILITAIRES
// ============================================================================

// Fonction qui simule un traitement lourd
func heavyProcessing(name string) string {
	time.Sleep(2 * time.Second) // Simule un traitement de 2 secondes
	return fmt.Sprintf("Traitement terminé pour %s", name)
}

// Fonction qui retourne une erreur (pattern Go)
func riskyOperation() (string, error) {
	// Simule une opération qui peut échouer
	if time.Now().Second()%2 == 0 {
		return "Succès!", nil // nil = pas d'erreur
	}
	return "", fmt.Errorf("opération échouée") // Retourne une erreur
}

// ============================================================================
// MAIN FUNCTION - Point d'entrée
// ============================================================================

func main() {
	fmt.Println("🚀 Goldorak Analytics - École Go")
	fmt.Println("📚 Chaque endpoint = une leçon de Go")
	fmt.Println("🌐 Parallèles avec JavaScript inclus")

	// Créer un nouveau router Gin
	r := gin.Default()

	// ============================================================================
	// ENDPOINT 1: STRUCTURES ET TYPES
	// ============================================================================
	r.GET("/lesson/structs", func(c *gin.Context) {
		// Créer des instances de structures
		user := User{Name: "John", Age: 25}

		// En JS : const user = { name: "John", age: 25 }

		c.JSON(http.StatusOK, gin.H{
			"lesson":  "Structures et Types",
			"concept": "Les structures sont comme des classes en JS",
			"example": gin.H{
				"go": user,
				"js_equivalent": map[string]interface{}{
					"user": map[string]interface{}{
						"name": "John",
						"age":  25,
					},
				},
			},
			"explanation": "Les structures Go sont des types personnalisés avec des champs nommés",
		})
	})

	// ============================================================================
	// ENDPOINT 2: MÉTHODES ET RECEIVERS
	// ============================================================================
	r.GET("/lesson/methods", func(c *gin.Context) {
		user := User{Name: "Jane", Age: 30}

		// Appeler des méthodes
		name := user.GetName() // Receiver par valeur
		user.SetAge(31)        // Receiver par pointeur

		c.JSON(http.StatusOK, gin.H{
			"lesson":  "Méthodes et Receivers",
			"concept": "Les méthodes sont des fonctions attachées à un type",
			"example": gin.H{
				"go": gin.H{
					"original_user":      User{Name: "Jane", Age: 30},
					"name_from_method":   name,
					"user_after_set_age": user,
				},
				"js_equivalent": map[string]interface{}{
					"class": `
class User {
    constructor(name, age) {
        this.name = name;
        this.age = age;
    }
    
    getName() { return this.name; }
    setAge(age) { this.age = age; }
}`,
				},
			},
			"explanation": "Les receivers permettent d'attacher des méthodes aux types",
		})
	})

	// ============================================================================
	// ENDPOINT 3: INTERFACES ET POLYMORPHISME
	// ============================================================================
	r.GET("/lesson/interfaces", func(c *gin.Context) {
		// Créer différents trackers
		google := GoogleTracker{APIKey: "abc123"}
		goldorak := GoldorakTracker{Privacy: true}

		// Polymorphisme : même interface, comportements différents
		googleResult := google.Track("page_view")
		goldorakResult := goldorak.Track("page_view")

		c.JSON(http.StatusOK, gin.H{
			"lesson":  "Interfaces et Polymorphisme",
			"concept": "Les interfaces définissent des comportements",
			"example": gin.H{
				"go": gin.H{
					"google_tracker":   googleResult,
					"goldorak_tracker": goldorakResult,
				},
				"js_equivalent": map[string]interface{}{
					"interface": `
interface Tracker {
    track(event: string): string;
}

class GoogleTracker implements Tracker {
    track(event: string) { return "Google: " + event; }
}

class GoldorakTracker implements Tracker {
    track(event: string) { return "Goldorak: " + event; }
}`,
				},
			},
			"explanation": "Le polymorphisme permet d'utiliser différents types avec la même interface",
		})
	})

	// ============================================================================
	// ENDPOINT 4: GOROUTINES ET CHANNELS
	// ============================================================================
	r.GET("/lesson/goroutines", func(c *gin.Context) {
		// Lancer des goroutines en parallèle
		ch1 := make(chan string)
		ch2 := make(chan string)

		// Goroutine 1 (comme un Worker en JS)
		go func() {
			result := heavyProcessing("Analytics")
			ch1 <- result
		}()

		// Goroutine 2
		go func() {
			result := heavyProcessing("Reports")
			ch2 <- result
		}()

		// Attendre les résultats (comme Promise.all en JS)
		result1 := <-ch1
		result2 := <-ch2

		c.JSON(http.StatusOK, gin.H{
			"lesson":  "Goroutines et Channels",
			"concept": "Concurrence légère et communication entre threads",
			"example": gin.H{
				"go": gin.H{
					"result1": result1,
					"result2": result2,
				},
				"js_equivalent": map[string]interface{}{
					"workers": `
// Web Workers
const worker1 = new Worker('worker1.js');
const worker2 = new Worker('worker2.js');

worker1.postMessage('Analytics');
worker2.postMessage('Reports');

// Promise.all
Promise.all([
    new Promise(resolve => worker1.onmessage = e => resolve(e.data)),
    new Promise(resolve => worker2.onmessage = e => resolve(e.data))
]).then(([result1, result2]) => {
    console.log(result1, result2);
});`,
				},
			},
			"explanation": "Les goroutines sont des threads légers, les channels permettent la communication",
		})
	})

	// ============================================================================
	// ENDPOINT 5: GESTION D'ERREURS
	// ============================================================================
	r.GET("/lesson/errors", func(c *gin.Context) {
		// Tester la gestion d'erreurs
		result, err := riskyOperation()

		var response gin.H
		if err != nil {
			response = gin.H{
				"lesson":  "Gestion d'Erreurs",
				"concept": "En Go, on gère les erreurs explicitement",
				"example": gin.H{
					"go": gin.H{
						"error":   err.Error(),
						"pattern": "result, err := riskyOperation()",
					},
					"js_equivalent": map[string]interface{}{
						"try_catch": `
try {
    const result = riskyOperation();
    console.log(result);
} catch (error) {
    console.error(error.message);
}`,
					},
				},
				"explanation": "Pas d'exceptions en Go, on retourne les erreurs explicitement",
			}
		} else {
			response = gin.H{
				"lesson":  "Gestion d'Erreurs",
				"concept": "Succès sans erreur",
				"example": gin.H{
					"go": gin.H{
						"result": result,
						"error":  nil,
					},
				},
				"explanation": "nil signifie 'pas d'erreur'",
			}
		}

		c.JSON(http.StatusOK, response)
	})

	// ============================================================================
	// ENDPOINT 6: POINTEURS (révision)
	// ============================================================================
	r.GET("/lesson/pointers", func(c *gin.Context) {
		user1 := User{Name: "John", Age: 25}
		user2 := User{Name: "Jane", Age: 25}

		// Sans pointeur (copie)
		modifyUserWithoutPointer(user1)

		// Avec pointeur (référence)
		modifyUserWithPointer(&user2)

		c.JSON(http.StatusOK, gin.H{
			"lesson":  "Pointeurs (Révision)",
			"concept": "Les pointeurs permettent de modifier l'original",
			"example": gin.H{
				"go": gin.H{
					"without_pointer": user1, // Age reste 25
					"with_pointer":    user2, // Age devient 30
				},
				"js_equivalent": map[string]interface{}{
					"objects": `
// En JS, les objets sont toujours des références
let user1 = {name: "John", age: 25};
let user2 = {name: "Jane", age: 25};

function modifyUser(user) {
    user.age = 30; // Modifie l'original
}

modifyUser(user1); // user1.age devient 30
modifyUser(user2); // user2.age devient 30`,
				},
			},
			"explanation": "En Go, on choisit : copie (sûr) ou référence (rapide)",
		})
	})

	// ============================================================================
	// ENDPOINT 7: NIL ET VALEURS ZÉRO
	// ============================================================================
	r.GET("/lesson/nil", func(c *gin.Context) {
		var ptr *User = nil
		var slice []int = nil
		var m map[string]int = nil

		c.JSON(http.StatusOK, gin.H{
			"lesson":  "Nil et Valeurs Zéro",
			"concept": "Nil représente l'absence de valeur pour certains types",
			"example": gin.H{
				"go": gin.H{
					"nil_pointer": ptr == nil,
					"nil_slice":   slice == nil,
					"nil_map":     m == nil,
				},
				"js_equivalent": map[string]interface{}{
					"null_undefined": `
// En JS
let obj = null;           // null
let arr = null;           // null
let value = undefined;    // undefined

console.log(obj === null);     // true
console.log(arr === null);     // true
console.log(value === undefined); // true`,
				},
			},
			"explanation": "nil est la valeur zéro pour les types de référence",
		})
	})

	// ============================================================================
	// ENDPOINTS DE BASE
	// ============================================================================

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Goldorak Analytics - École Go",
			"lessons": []string{
				"/lesson/structs - Structures et Types",
				"/lesson/methods - Méthodes et Receivers",
				"/lesson/interfaces - Interfaces et Polymorphisme",
				"/lesson/goroutines - Goroutines et Channels",
				"/lesson/errors - Gestion d'Erreurs",
				"/lesson/pointers - Pointeurs (Révision)",
				"/lesson/nil - Nil et Valeurs Zéro",
			},
			"tip": "Chaque endpoint est une leçon interactive avec des parallèles JavaScript",
		})
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"message": "Goldorak Go School is running!",
		})
	})

	// Démarrer le serveur
	fmt.Println("📡 Server starting on http://localhost:8080")
	fmt.Println("🎓 Visitez /lesson/* pour les leçons")

	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// ============================================================================
// FONCTIONS UTILITAIRES POUR LES EXEMPLES
// ============================================================================

// Fonction SANS pointeur (copie)
func modifyUserWithoutPointer(user User) {
	user.Age = 30 // Modifie seulement la copie locale
}

// Fonction AVEC pointeur (référence)
func modifyUserWithPointer(user *User) {
	user.Age = 30 // Modifie l'original
}
