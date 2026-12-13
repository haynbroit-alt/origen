# Format du manifeste

Un manifeste v1 décrit une affirmation, des variables entières finies, une expression booléenne et un nombre maximal d’évaluations. Les champs inconnus, valeurs dupliquées, types incorrects et données JSON supplémentaires sont rejetés.

```json
{
  "version": 1,
  "claim": "Ajouter y ne réduit jamais x",
  "variables": [
    {"name": "x", "values": [0, 1, 2]},
    {"name": "y", "values": [-1, 0, 1]}
  ],
  "assertion": {
    "op": "gte",
    "args": [
      {"op": "add", "args": [{"op": "var", "name": "x"}, {"op": "var", "name": "y"}]},
      {"op": "var", "name": "x"}
    ]
  },
  "budget": 9
}
```

## Expressions permises

- Nombres : `{"op":"const","value":12}` et `{"op":"var","name":"x"}`.
- Arithmétique entière : `add` et `mul` avec au moins deux arguments; `sub` avec exactement deux; `min` et `max` avec au moins deux.
- Comparaisons numériques : `eq`, `ne`, `lt`, `lte`, `gt`, `gte`, chacune avec deux arguments.
- Logique : `and` et `or` avec au moins deux arguments; `not` avec un; `implies` avec deux.

Les comparaisons produisent des booléens; l’assertion racine doit en produire un. Les opérateurs sont intégrés et fermés : pas d’appel de fonction, d’expression shell, de regex, d’accès fichier ou de calcul fourni par le manifeste.

## Ordre et limites

Les combinaisons sont visitées en profondeur dans un ordre canonique : variables triées par nom, puis valeurs de chaque variable triées par ordre croissant. Le parcours ne dépend donc pas de l’ordre des variables ou des valeurs dans le manifeste. Après parcours complet, le moteur retient le contre-exemple qui minimise d’abord la somme des valeurs absolues, puis l’ordre lexicographique des valeurs selon les noms de variables triés. Si le budget interrompt la recherche, seul un préfixe de cet ordre canonique a été évalué et un éventuel témoin partiel n’est pas certifié.

Le tri sert uniquement à l’énumération : les listes du manifeste restent dans leur ordre déclaré, qui est conservé dans le manifeste normalisé et lié à son empreinte SHA-256.

Plafonds de cette version : manifeste de 1 Mio maximum, 32 variables, 128 valeurs par variable, 256 nœuds d’expression, profondeur 32 et budget entre 1 et 1 000 000 d’évaluations. Les multiplications et la taille exacte du produit cartésien utilisent des entiers arbitraires; le budget empêche de parcourir indéfiniment un domaine gigantesque.

Les valeurs d’une variable doivent être des entiers JSON représentables sur 64 bits. Les résultats arithmétiques intermédiaires ne sont pas limités à 64 bits.
