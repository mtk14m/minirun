# minirun

minirun est un petit moteur de conteneurs inspiré de Docker, écrit en Go.
Son objectif est d’explorer les mécanismes qui permettent d’exécuter des
processus dans des environnements isolés, avec une implémentation simple
et progressive.

## État du projet

Le projet est en cours de démarrage. Le dépôt contient pour l’instant un
programme Go qui affiche `Bonjour` suivi de la liste des arguments
du processus (`os.Args`). La création et l’exécution de conteneurs ne sont
pas encore implémentées.

## Prérequis

- Go : la version déclarée dans `go.mod` est `1.27.3`.
- Linux pour la future exécution de conteneurs reposant sur les mécanismes
  d’isolation du noyau Linux. Sur macOS ou Windows, prévoir une machine
  virtuelle Linux pour cette partie.

## Développement

Depuis la racine du dépôt, les commandes Go habituelles sont :

```sh
go build -o minirun .
go run .
```

Pour transmettre des arguments au programme :

```sh
go run . hello world
```

Le programme affiche `Bonjour` suivi du chemin de l’exécutable et des
arguments fournis. Avec `go run`, ce chemin correspond à un exécutable
temporaire généré par Go.

## Structure du dépôt

```text
.
├── main.go       # Point d’entrée actuel
├── go.mod        # Déclaration du module Go
├── cmd/          # Répertoire prévu pour les commandes
├── internal/     # Répertoire prévu pour l’implémentation interne
└── docs/         # Répertoire prévu pour la documentation
```

## Pistes de développement

- Exécuter un processus dans des namespaces Linux.
- Isoler le système de fichiers du conteneur.
- Limiter les ressources avec les cgroups.
- Proposer une interface en ligne de commande simple.

Ces éléments décrivent les prochaines étapes envisagées, pas des
fonctionnalités déjà disponibles.
