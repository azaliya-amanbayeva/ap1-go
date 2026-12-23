# Week 2 — Book Catalog
The catalog uses a slice to store books and maintain their insertion order. A map stores book IDs and their positions in the slice, which allows fast searching by ID. This approach avoids storing duplicate copies of books. The catalog also handles duplicate IDs and missing books by returning appropriate errors.
## A1. Rename
Only the book in the slice needs to be updated because the map stores its position, not a copy of the book. This avoids storing the same book twice.
## A4. SliceCatalog
Catalog is faster for 100,000 books because its map provides an average O(1) lookup by ID. SliceCatalog uses a linear search with O(n) time complexity because it may need to check every book.