## Go + PostgreSQL Transaction (ACID) Example

This project demonstrates how to use **transactions** in **Go** with **PostgreSQL**
to create an **order** and its **payment** within a single operation.

### Goal

* Create Order and Payment inside one transaction
* If any error occurs → **ROLLBACK**
* If everything succeeds → **COMMIT**
* Apply **ACID principles** in practice

### Technologies

* Go (`database/sql`)
* PostgreSQL
* `github.com/lib/pq`

