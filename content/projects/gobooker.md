title: GoBooker
summary: Pick a concert seat on a live map with protection against double booking.
category: Consumer
stack: Go, Next.js, CockroachDB, Docker
image: /images/projects/gobooker.webp
code: https://github.com/RainyinSaiGon/GoBooker
demo:
featured: false
---
## The last available seat

Two people can see the same free seat before either confirms. The database allows only one active booking per seat. A concurrency test sends 40 requests for the same seat.

## The booking flow

The seat map distinguishes a free seat, the current selection, a personal booking and a seat taken by someone else. Customers can also cancel a booking.
