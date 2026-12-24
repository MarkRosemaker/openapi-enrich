# Roadmap

Work not yet done. An entry is deleted once it is.

## Recording

- **Keep what was recorded when a call fails:** the command writes the
  recordings only once all calls are made, so one that fails loses the
  answers of those before it, and the calls count against an API's limit.

## Parameters

- **Numbers in a query:** `52.5` is taken for a string, so `lat=52` and
  `lat=52.5` become a string or a number. `01234` is taken for an integer,
  which loses its zero. Both would change parameters that are inferred
  already.
- **A header that some calls leave out** stays required.
- **Names of path parameters** after another one: `/days/2026/12/24` becomes
  `/days/{dayId}/{2026Id}/{12Id}`.

## Paths

- **The same operation ID twice:** `/user/posts` and `/users/7/posts` both
  give `ListUserPosts`, and the document is invalid.
- **A path beside the server's base path:** with the server
  `https://api.example.com/v1`, a call to `/v2/users` is added as the path
  `/v2/users`, which stands for `/v1/v2/users`.

## XML

- **A list seen with one element, then with several,** fails: the first is
  taken for a single value.
- **Text beside attributes** is lost, as the `9.5` of
  `<price currency="USD">9.5</price>`.
- **An attribute and a child element of one name** meet in one property, which
  is then required twice.

## JSON

- **Integers beyond the largest `int64`,** such as 18446744073709551615, are
  taken for a number, which loses their last digits.
