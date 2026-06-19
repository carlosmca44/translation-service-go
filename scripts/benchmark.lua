-- benchmark.lua for wrk
-- Usage: wrk -t2 -c2 -d30s -s scripts/benchmark.lua http://localhost:5678/webhook/translate

local body = '{"input_data":{"a":"hello","b":"world","c":{"d":"nested"}},"input_language":"en","target_languages":["es","fr","de"]}'

wrk.method = "POST"
wrk.body = body
wrk.headers["Content-Type"] = "application/json"
