title: GoBooker
summary: Find a concert, choose a seat and recover if someone else books it first.
category: Consumer
stack: Go, Next.js, CockroachDB, Docker
image: /images/projects/gobooker-overview.webp
code: https://github.com/RainyinSaiGon/GoBooker
demo:
featured: true
thumbnail: /images/projects/gobooker-card.webp
alt: GoBooker concert grid with dates, venues and available seats.
screen: /images/projects/gobooker-seats.webp | The seat map highlights B9 and repeats the row and seat number beside the booking button.
screen: /images/projects/gobooker-bookings.webp | My bookings shows the confirmed seat, venue and date, with an option to cancel.
---
## Two fans, one seat

A seat can sell between opening the map and pressing Book. A unique index in CockroachDB allows only one active booking per seat. A test sends 40 simultaneous requests and checks that exactly one succeeds.

## Handling a conflict

The Go backend retries transaction conflicts. If another fan already booked the seat, the API returns HTTP 409 and the app asks the customer to pick again. Cancelling a reservation releases the seat for someone else.
