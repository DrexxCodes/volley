# plan

Helpers for pricing tier limits (`models.PlanLimits`).

- `Under`, `Enabled`, `MB` apply the "-1 means unlimited" rule everywhere the same way.
- `RegionAllowed` checks a region slug against a plan (`"*"` means all regions).
- `Validate` checks the numbers an admin types into the plan editor.
- `Defaults` holds the factory values of Free, Pro and Scale. The live values come from the database and the super admin edits them, so Defaults only seeds a new install and the local dev store.
