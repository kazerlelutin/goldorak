# Goldorak - Analytics RGPD-Friendly

Un service d'analytics simple, rapide et respectueux de la vie privée, compatible RGPD sans nécessiter d'acceptation de cookies.

## 🚀 Fonctionnalités

- **Tracking sans cookies** - Utilise un fingerprinting léger et anonymisé
- **Conformité RGPD** - Anonymisation automatique des IPs, pas de données personnelles
- **Performance** - Stockage SQLite optimisé, API REST rapide
- **Dashboard simple** - Interface web pour visualiser les métriques
- **API d'intégration** - Facile à intégrer dans vos sites web

## 📊 Métriques collectées

- Pages vues
- Temps de session
- Sources de trafic (referrer)
- User Agent (anonymisé)
- Géolocalisation approximative (pays uniquement)

## 🛠️ Installation

```bash
# Cloner le projet
git clone <repository>
cd goldorak

# Installer les dépendances
go mod tidy

# Lancer le serveur
go run cmd/goldorak/main.go
```

## 🔧 Configuration

Le serveur démarre par défaut sur `http://localhost:8080`

Variables d'environnement disponibles :

- `GOLDORAK_PORT` - Port du serveur (défaut: 8080)
- `GOLDORAK_DB_PATH` - Chemin vers la base SQLite (défaut: ./data/goldorak.db)

## 📖 Utilisation

### Intégration JavaScript

```javascript
// Script de tracking simple
;(function () {
  var script = document.createElement('script')
  script.src = 'http://localhost:8080/track.js'
  script.async = true
  document.head.appendChild(script)
})()
```

### API REST

```bash
# Envoyer un événement de page vue
curl -X POST http://localhost:8080/api/events \
  -H "Content-Type: application/json" \
  -d '{
    "type": "pageview",
    "url": "https://example.com/page",
    "title": "Ma Page",
    "referrer": "https://google.com"
  }'
```

## 🏗️ Architecture

```
goldorak/
├── cmd/goldorak/          # Point d'entrée principal
├── internal/              # Code privé de l'application
│   ├── api/              # Handlers HTTP et routes
│   ├── database/         # Couche de persistance
│   ├── models/           # Structures de données
│   └── services/         # Logique métier
├── web/                  # Assets statiques (dashboard)
└── data/                 # Base de données SQLite
```

## 🎯 Roadmap

- [ ] Dashboard avec graphiques
- [ ] Export des données
- [ ] Agrégation en temps réel
- [ ] Notifications par email
- [ ] Support multi-sites
- [ ] API d'authentification

## 📝 Licence

MIT License - voir le fichier LICENSE pour plus de détails.
