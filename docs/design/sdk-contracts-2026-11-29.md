# Search, dates and response contracts

Catalog searches normalize whitespace and stay within the accepted query length.
Non-nil empty start/finish dates explicitly clear dates; nil preserves them.
These existing consumer contracts are now included in the independent module.

JSON-returning requests reject empty/whitespace bodies. List mutations require
a returned status, rejecting null or incomplete results. Zero score/progress
values remain valid. DELETE operations with no response value still accept 204.

Response, mutation and source-search tests use httptest, without real accounts.
