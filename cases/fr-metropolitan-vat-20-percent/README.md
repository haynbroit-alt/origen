# French metropolitan VAT at 20%: bounded case study

This illustrative case checks one exact arithmetic relationship for a hypothetical operation in metropolitan France assumed to qualify for the standard 20% VAT rate. It does not determine whether an actual product or service qualifies for that rate.

## Official sources

- French Ministry of Economy, “Entreprises : ce que vous devez savoir sur la TVA,” written January 15, 2026: <https://www.economie.gouv.fr/entreprises/gerer-sa-fiscalite-et-ses-impots/autres-impots-et-taxes/entreprises-ce-que-vous-devez-savoir-sur-la-tva>. It states that the normal rate is 20% in metropolitan France, and that reduced and special rates also exist.
- BOFiP, “TVA - Liquidation - Taux - Généralités,” published May 14, 2025, §§50–60: <https://bofip.impots.gouv.fr/bofip/1380-PGP.html/identifiant%3DBOI-TVA-LIQ-10-20250514>. It gives `HT = TTC × 100/(100+T)` and lists `0.833` as the conversion coefficient at 20%; that decimal coefficient is rounded. This fixture uses the exact fraction `100/120 = 5/6`, not `0.833`.

Sources were consulted on December 13, 2026.

## Bounded claim

The manifest tests whether both candidate TTC amounts, 11,999 and 12,000 euro cents, correspond to 10,000 euro cents HT at the hypothetical 20% rate. Rearranging the BOFiP formula gives the exact integer comparison `TTC_cents × 5 = HT_cents × 6`, so the manifest checks `ttc_cents × 5 = 60,000`.

- `11,999 × 5 = 59,995`, so the assertion is false.
- `12,000 × 5 = 60,000`, so the assertion is true.

Expected result: `COUNTEREXAMPLE_FOUND`, with witness `ttc_cents=11999`, `evaluated=2`, and `space_size="2"`. The budget equals the two-element domain, so the search is complete.

This case does not verify the applicable tax rate for a real sale, reduced rates, exemptions, mixed-rate invoices, or rounding rules for other amounts. It proves only that the stated equation fails for 11,999 cents and holds for 12,000 cents under the encoded hypothetical assumption.

## Reproduce

From the repository root:

```sh
go run ./cmd/origen check cases/fr-metropolitan-vat-20-percent/manifest.json > /tmp/fr-vat-result.json
go run ./cmd/origen verify cases/fr-metropolitan-vat-20-percent/manifest.json /tmp/fr-vat-result.json
```

The adjacent Go test checks the expected witness, exhaustive evaluation, stored result, and successful replay.
