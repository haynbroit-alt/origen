# La Poste metropolitan letter limits: bounded case study

This case tests six published limits for a letter or postcard addressed to metropolitan France. Dimensions and weight refer to the shipment in its final presented form, including packaging and contents for gross weight.

## Official source

La Poste, “Conditions générales de vente applicables aux prestations courrier-colis,” version October 6, 2026: <https://www.laposte.fr/conditions-generales-de-vente>. Annex 1, for France metropolitan, DROM-COM, Andorra and Monaco, lists the “Lettre ou carte” limits:

- Minimum length 14 cm and width 9 cm.
- Maximum sum of length, width and thickness 100 cm, maximum length 60 cm, and maximum thickness 3 cm.
- Maximum weight 2 kg.

The table places the sum under “Dimensions maximales.” La Poste’s help page states directly that the sum must not exceed 100 cm: <https://aide.laposte.fr/contenu/quelles-sont-les-dimensions-autorisees-pour-les-lettres-et-les-colissimo?t=a>.

Source consulted on December 13, 2026.

## Bounded claim

The manifest asks whether both candidate shipments comply with the listed letter limits. Length is fixed at 60 cm, thickness at 3 cm, gross weight at 2,000 g, and width takes the two values 37 cm and 38 cm. The assertion checks the six limits independently through a conjunction.

- `60 + 37 + 3 = 100`: all six limits pass.
- `60 + 38 + 3 = 101`: only the maximum dimension-sum limit fails.

Expected result: `COUNTEREXAMPLE_FOUND`, with witness `length_cm=60, width_cm=38, thickness_cm=3, weight_g=2000`, `evaluated=2`, and `space_size="2"`. The budget covers the entire two-value space.

This fixture tests only those dimensional and gross-weight limits for a letter/card sent to metropolitan France. It does not verify admissible contents, a particular postal service or its special conditions, price, or any other destination.

## Reproduce

From the repository root:

```sh
go run ./cmd/origen check cases/fr-metropolitan-postal-letter-limits/manifest.json > /tmp/fr-letter-result.json
go run ./cmd/origen verify cases/fr-metropolitan-postal-letter-limits/manifest.json /tmp/fr-letter-result.json
```

The adjacent Go test checks the expected witness, exhaustive evaluation, stored result, and successful replay.
