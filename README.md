### Data race check:
First terminal: <code> go run -race . </code> <br>
Second terminal: <br>
<code> 
for i in {1..20}; do
curl -s -X POST http://localhost:8080/data \
    -H "Content-Type: application/json" \
    -d "{\"key\": \"k$i\", \"value\": \"v$i\"}" &
curl -s http://localhost:8080/data/k$i &
curl -s http://localhost:8080/stats &
done
wait
</code>