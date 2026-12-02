{:ok, input} = File.read("../input/01-input.txt")
[left_raw, right_raw] = String.trim(input) 
|> String.split("\n") 
|> Enum.map(fn l -> String.split(l, "   ") end) 
|> Enum.zip() 
|> Enum.map(fn t -> Tuple.to_list(t) end)
left = Enum.map(left_raw, fn n -> String.to_integer(n) end)
right = Enum.map(right_raw, fn n -> String.to_integer(n) end)

difference = Enum.zip(Enum.sort(left), Enum.sort(right)) 
|> Enum.map(fn {l, r} -> abs(l-r) end) 
|> Enum.sum()
IO.puts("Part 1 result: #{difference}")

similarity = Enum.map(left, fn l -> 
  Enum.count(Enum.filter(right, fn r -> l == r end)) * l 
end)
|> Enum.sum()
IO.puts("Part 2 result #{similarity}")
