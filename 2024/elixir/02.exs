defmodule Reports do 
  def is_safe(levels) do
    [first, second | _] = levels
    cond do
      first < second -> 
        Enum.chunk_every(levels, 2, 1, :discard) 
        |> Enum.all?(fn [a, b] -> a < b && b-a < 4 end) 
      first > second ->
        Enum.chunk_every(levels, 2, 1, :discard) 
        |> Enum.all?(fn [a, b] -> a > b && a-b < 4 end) 
      first == second ->
        false
    end
  end

  def dampened_is_safe(levels) do
    safe = 0..length(levels)
    |> Enum.map(fn i -> 
      Enum.reject(Enum.with_index(levels), fn {_, idx} -> idx == i end) 
    end)
    |> Enum.map(fn levels -> 
      Enum.map(levels, fn  {level, _} -> level end) 
    end)
    |> Enum.map(&Reports.is_safe/1)
    Enum.any?(safe) 
  end
end

{:ok, input} = File.read("../input/02-input.txt")
reports = String.trim(input)
|> String.split("\n")
|> Enum.map(fn line -> String.split(line, " ") end)
|> Enum.map(fn line -> Enum.map(line, fn chunk ->  String.to_integer(chunk) end) end)
|> Enum.to_list()

safe_count = Enum.filter(reports, &Reports.is_safe/1) 
|> Enum.count()
IO.puts("Part 1 solution: #{safe_count}") 
 
dampened_safe_count = Enum.filter(reports, &Reports.dampened_is_safe/1) 
|> Enum.count()
IO.puts("Part 2 solution: #{dampened_safe_count}") 
