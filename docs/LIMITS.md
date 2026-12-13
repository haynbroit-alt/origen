# Portée et limites

ORIGEN est un moteur local de recherche exhaustive bornée sur un produit cartésien de valeurs entières déclarées. Il répond à une question étroite : l’expression booléenne tient-elle sur les combinaisons inspectées ?

## Ce qu’un résultat signifie

- `COUNTEREXAMPLE_FOUND` signifie que le domaine entier a été évalué et que l’expression est fausse pour le témoin retenu. Le témoin minimise d’abord la somme des valeurs absolues, puis l’ordre lexicographique des valeurs selon les noms de variables triés.
- `NO_COUNTEREXAMPLE_IN_DECLARED_SPACE` signifie que chaque combinaison du domaine fini a été évaluée et a satisfait l’expression.
- `SEARCH_INCOMPLETE` signifie que le budget a interrompu la recherche avant épuisement. Le résultat peut contenir le meilleur témoin rencontré, mais sa minimalité n’est pas certifiée.

Aucun de ces états n’établit une loi universelle, une vérité empirique, la pertinence du domaine choisi ou la qualité de l’affirmation. Les variables et valeurs sont fournies par l’utilisateur; aucune donnée du monde réel n’est collectée.

## Vérification reproductible

Le résultat contient la version du moteur, l’empreinte SHA-256 du manifeste normalisé, le nombre d’évaluations, la taille exacte du domaine et, si trouvé, le témoin. La commande `verify` relit le manifeste, relance le même balayage déterministe et compare tous les champs du résultat.

Cette vérification établit la reproductibilité locale sous la même version et le même manifeste; `verified` ne vaut vrai qu’après un parcours complet. Elle n’authentifie pas qui a créé les fichiers, ne constitue pas une signature indépendante et ne protège pas contre la modification du binaire ou du code source.

## Frontières techniques

- Le manifeste est une donnée, jamais du code exécuté.
- Les expressions sont un ensemble fermé d’opérateurs arithmétiques et logiques purs.
- Aucun réseau, modèle, service, shell, connecteur, écriture de résultat implicite ou dépense n’est utilisé.
- Le calcul arithmétique intermédiaire utilise une précision arbitraire; les entrées restent des entiers 64 bits.
- Les plafonds de taille, de complexité et d’évaluations bornent le travail demandé.

Le dépôt ne fournit pas de sandbox système pour un programme tiers : il n’en exécute aucun. Il ne remplace pas une preuve formelle, un validateur indépendant de domaine ou une mesure expérimentale.
