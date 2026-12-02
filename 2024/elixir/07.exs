defmodule BridgeRepair do
end

{:ok, input} = File.read("../input/07-test-input.txt")


equations = input
|> String.trim()
|> String.split("\n")
|> Enum.map(fn row -> row
  |> String.split(":")
  |> Enum.map(fn [result, ops_raw] -> 
    ops = ops_raw
    |> String.trim()
    |> String.split(" ")
    |> Enum.map(String.to_integer)
    {ops, String.to_integer(result)}
  end)
end)

IO.inspect(equations, charlist: :aslist)

IO.puts("Part 1 result: ")

