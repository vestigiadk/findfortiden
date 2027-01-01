#!/bin/sh
# Stopper, hvis mappen mangler noget fra main på GitHub. En gammel import sletter nye oplysninger, og en gammel
# opsætning får OpenTofu til at foreslå at slette det, den ikke kender. En branch oven på main er i orden.
cd "$(dirname "$0")" || exit 1
git fetch --quiet origin main || { echo "Kunne ikke hente main fra GitHub og ved derfor ikke, om mappen er opdateret." >&2; exit 1; }
git merge-base --is-ancestor FETCH_HEAD HEAD && exit
echo "Mappen mangler $(git rev-list --count HEAD..FETCH_HEAD) commits fra main. Opdatér den først, f.eks. med git pull." >&2
exit 1
