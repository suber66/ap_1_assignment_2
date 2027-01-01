## Checkpoint – week 4 practice, 01.01.2027

Dias, SE-2533. Reviewer: Tamerlan.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 7:31, 0 hint(s) – The original, not a copy.
- Change race: How many since last time? – 3/3 tests in 2:48.
- Warm-up from memory: 3 of 9 right from memory.
- Checker: 7 of 10 requirements passed; 1101 parallel requests sent, 1101 counted.
- Recall: 6 of 6 answers about my code exactly right.

### Official check (A2 handout)

| #   | Check                       | Result          | Note                                                                           |
| --- | --------------------------- | --------------- | ------------------------------------------------------------------------------ |
| 1   | starts with -race, 405, 404 | Passed          | –                                                                              |
| 2   | 400 and 404, both counted   | Failed          | curl -i -d '{"key":"k2"}' localhost:8080/data - got 201, everything else is ok |
| 3   | load generator, no race     | Could not check | can't check because don't have ./cmd/load                                      |
| 4   | Ctrl+C under load           | Passed          | –                                                                              |

- The place, or “none found”: "none found"
- Why it is too long – or why every line there needs the lock: Set and Delete needs to lock, Snapshot and Get needs Rlock

#### Requirements sweep

| ID  | Requirement                                                                  | Result  | Note                         |
| --- | ---------------------------------------------------------------------------- | ------- | ---------------------------- |
| H1  | POST /data stores the pair: 201; bad JSON, missing or empty field: 400       | Problem | doesn't check for valid json |
| H2  | GET /data returns all pairs as one JSON object                               | OK      | –                            |
| H3  | GET /data/{key}: 200 or 404                                                  | OK      | –                            |
| H4  | DELETE /data/{key}: 200 or 404                                               | OK      | –                            |
| H5  | GET /stats: requests, keys, uptime_seconds                                   | OK      | –                            |
| H6  | Method patterns on ServeMux: wrong method 405, unknown path 404              | OK      | –                            |
| C1  | The store is protected by a mutex                                            | OK      | –                            |
| C2  | The request counter is protected                                             | OK      | –                            |
| C3  | Every request is counted, also 400, 404 and 405                              | OK      | –                            |
| C4  | go run -race . reports nothing under load; the README says how it was tested | OK      | –                            |
| W1  | Prints requests and keys every 5 seconds with a time.Ticker                  | OK      | –                            |
| W2  | Stops on a signal, the loop uses select                                      | OK      | –                            |
| W3  | Stops the ticker and reports; main waits for it                              | OK      | –                            |
| D1  | main catches SIGINT and SIGTERM                                              | OK      | –                            |
| D2  | Shutdown with a timeout; running requests finish                             | OK      | –                            |
| D3  | http.ErrServerClosed is not an error; final message, exit code 0             | OK      | –                            |
| G1  | Store[K comparable, V any] with Set, Get, Delete, Snapshot (a copy)          | OK      | –                            |
| G2  | The server uses Store[string, string]                                        | OK      | –                            |

### Checker (check.go)

| ID  | Requirement                                                            | Result | Note                                                                                                                                                              |
| --- | ---------------------------------------------------------------------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| H1  | POST /data stores the pair: 201; bad JSON, missing or empty field: 400 | Failed | POST without a value: want 400, got 201 {"key":"chk489600-b","value":""}; POST with an empty key: want 400, got 201 {"key":"","value":"v"}                        |
| H2  | GET /data returns all pairs as one JSON object                         | Failed | GET /data is one object with all pairs: want 200 and "chk489600-a":"v1" inside, got 200 [{"key":"chk489600-a","value":"v1"},{"key":"chk489600-b","value":""},{... |
| H3  | GET /data/{key}: 200 or 404                                            | Failed | the 404 is one JSON value too: want one JSON value, application/json, got "text/plain; charset=utf-8" 404 Can't find pair                                         |
| H4  | DELETE /data/{key}: 200 or 404                                         | Passed | –                                                                                                                                                                 |
| H5  | GET /stats: requests, keys, uptime_seconds                             | Passed | –                                                                                                                                                                 |
| H6  | Method patterns on ServeMux: wrong method 405, unknown path 404        | Passed | –                                                                                                                                                                 |
| C1  | The store is protected by a mutex                                      | Passed | –                                                                                                                                                                 |
| C2  | The request counter is protected                                       | Passed | –                                                                                                                                                                 |
| C3  | Every request is counted, also 400, 404 and 405                        | Passed | –                                                                                                                                                                 |
| D2  | Shutdown with a timeout; running requests finish                       | Passed | –                                                                                                                                                                 |

### Sabotage – my hunt

| Step                | What I wrote                                                                                                                                                                                                                                                                                                             |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Proof               | go run -race . for i in {1..20}; do curl -s -X POST http://localhost:8080/data \ -H "Content-Type: application/json" \ -d "{\"key\": \"k$i\", \"value\": \"v$i\"}" & curl -s http://localhost:8080/data/k$i & curl -s http://localhost:8080/stats & done wait Got: concurrent map read and write Expected: Nothing wrong |
| The bug and why     | store.go lock ends after the Snapshot                                                                                                                                                                                                                                                                                    |
| The harmless change | store.go initial map size is 64                                                                                                                                                                                                                                                                                          |

### Fix before Sunday 23:59

- [x] H1 – POST without a value: want 400, got 201 {"key":"chk489600-b","value":""}; POST with an empty key: want 400, got 201 {"key":"","value":"v"} _(Checker)_
- [x] H2 – GET /data is one object with all pairs: want 200 and "chk489600-a":"v1" inside, got 200 [{"key":"chk489600-a","value":"v1"},{"key":"chk489600-b","value":""},{... _(Checker)_
- [x] H3 – the 404 is one JSON value too: want one JSON value, application/json, got "text/plain; charset=utf-8" 404 Can't find pair _(Checker)_
- [x] C3 – 400 and 404, both counted: curl -i -d '{"key":"k2"}' localhost:8080/data - got 201, everything else is ok _(Official check by Tamerlan)_
- [x] H1 – doesn't check for valid json _(Official check by Tamerlan)_

### Ping-pong cards I answered

| Card                      | Req. | Topic                    | Result | My prediction                                       | Did what A2 asks |
| ------------------------- | ---- | ------------------------ | ------ | --------------------------------------------------- | ---------------- |
| One slow handler          | C1   | Goroutines and WaitGroup | ✓      | GET /stats will not be affected by GET /data        | –                |
| A slice as a key          | G2   | Generics                 | ✓      | It won't work because []string cannot be comparable | –                |
| The error that is not one | D3   | Graceful shutdown        | ✓      | –                                                   | –                |

### Recall – my code from memory

| Question                                                                         | My answer                                   | Result |
| -------------------------------------------------------------------------------- | ------------------------------------------- | ------ |
| The exact name and type of your request counter, and the line that increases it. | requests *atomic.int64                      | ✓      |
| Which of your store methods use RLock, which use Lock?                           | Snapshot and Get RLock, Set and Delete Lock | ✓      |
| Write the case that stops your worker, word for word.                            | case <-ctx.Done()                           | ✓      |
| The line in main that waits for the worker.                                      | wg.Wait()                                   | ✓      |
| The timeout of your Shutdown, and the context it is made from.                   | 5 seconds and context.Background()          | ✓      |
| The full signature of your Get method, with the receiver.                        | func (s *Store[K,V]) Get(key K) (V, bool)   | ✓      |

### To revise before the Defence Quiz

- HTTP: routes, statuses, JSON – Lecture 4: ServeMux patterns, 400 / 404 / 405, header – status – body.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)