# ORIGEN

**ORIGEN parcourt un espace fini à la recherche d’un contre-exemple à une règle déclarative.** Il vérifie des invariants arithmétiques sur des domaines entiers explicites, puis permet de rejouer le résultat. C’est un moteur de recherche de cas réfutants — pas un agent qui planifie ou exécute des actions.

## En 30 secondes

```sh
go run ./cmd/origen check examples/decreasing-addition.json > result.json
go run ./cmd/origen verify examples/decreasing-addition.json result.json
```

Le premier exemple trouve immédiatement `x=0, y=-2` contre l’affirmation « ajouter y ne réduit jamais x ». Le second exemple balaie les cinq valeurs déclarées et ne trouve aucun contre-exemple dans ce petit domaine :

```sh
go run ./cmd/origen check examples/nonnegative-doubling.json
```

Le moteur choisit le contre-exemple de plus petite somme des valeurs absolues. En cas d’égalité, il compare les valeurs lexicographiquement après tri des variables par nom. Ce minimum n’est certifié qu’après parcours complet du domaine; une recherche interrompue peut conserver un témoin candidat sans le certifier.

## Trois résultats possibles

- `COUNTEREXAMPLE_FOUND` : le domaine fini a été parcouru en entier et le contre-exemple minimal selon le critère ci-dessus a été trouvé.
- `NO_COUNTEREXAMPLE_IN_DECLARED_SPACE` : toutes les combinaisons du domaine fini ont été évaluées.
- `SEARCH_INCOMPLETE` : le budget a interrompu le parcours; un témoin partiel peut être présent, mais sa minimalité n’est pas certifiée.

Même un balayage complet ne prouve rien hors du domaine énuméré. Le SHA-256 identifie le manifeste normalisé; il ne signe pas son auteur et ne certifie pas les valeurs choisies.

## Une architecture volontairement étroite

Le programme lit un manifeste JSON strict et n’accepte qu’un petit langage d’expressions arithmétiques et logiques intégré. Il énumère des affectations, utilise des entiers de précision arbitraire pour éviter les débordements de calcul et produit un résultat JSON. `verify` relance la recherche et compare le résultat entier.

Le prototype ne charge pas de code utilisateur, n’appelle ni réseau ni modèle, n’ouvre aucun connecteur, ne réalise aucune action externe et ne manipule pas d’argent. Il n’essaie pas de choisir une mission : il aide à mettre à l’épreuve une règle précise sur un espace de cas que l’on peut inspecter.

## Développer et tester

Prérequis : Go 1.22 ou plus récent; aucune dépendance externe.

```sh
gofmt -w ./cmd ./internal
go test ./...
go test -race ./...
go vet ./...
go build -o /tmp/origen ./cmd/origen
```

`go test ./...` inclut un oracle de référence indépendant qui compare le moteur et `Verify` sur 1 200 manifestes générés avec une graine fixe. Lorsqu’un cas généré diverge de la recherche, le test indique la graine, l’index et le manifeste; les contrôles finaux précisent le statut ou l’opérateur qui n’aurait pas été couvert.

Le format d’entrée, les opérateurs autorisés et les plafonds sont détaillés dans [`docs/MANIFEST.md`](docs/MANIFEST.md). La portée et les limites de confiance sont décrites dans [`docs/LIMITS.md`](docs/LIMITS.md).
