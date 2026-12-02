defmodule Gallivant do
  @offsets %{"^" => {0, 1}, ">" => {1, 0}, "v" => {0, -1}, "<" => {-1, 0}}
  @clockwise %{"^" => ">", ">" => "v", "v" => "<", "<" => "^"}
  
  def update_position(pos, dir, cells) do
    {x, y} = pos
    {x_offset, y_offset} = @offsets[dir]
    new_pos = {x+x_offset, y+y_offset}
    case cells[new_pos] do
      "#" ->
        {pos, @clockwise[dir]}
      nil ->
        :out_of_bounds
      _ ->
        {new_pos, dir}
    end
  end
end

{:ok, input} = File.read("../input/06-input.txt")

grid = input 
|> String.trim
|> String.split("\n") 
|> Enum.reverse
|> Enum.map(&String.graphemes/1)
|> Enum.with_index
|> Enum.map(fn {row, y} -> 
  row
  |> Enum.with_index
  |> Enum.map(fn {val, x} -> {{x, y}, val} end)
end)
|> Enum.concat

cells = Map.new(grid)

{start_pos, start_dir} =  grid
|> Enum.find(fn {_pos, val} -> val in ["^", ">", "v", "<"] end)


visited = Stream.iterate(0, & &1 + 1)
|> Enum.reduce_while(
{start_pos, start_dir, MapSet.new([start_pos])}, 
fn _i, {pos, dir, visited} ->
  case Gallivant.update_position(pos, dir, cells) do
    {new_pos, new_dir} ->
      {:cont, {new_pos, new_dir, visited |> MapSet.put(new_pos)}}
    :out_of_bounds ->
      {:halt, visited}
    end     
end)

path_length = MapSet.size(visited)
IO.puts("Part 1 result: #{path_length}")


loop_count = visited
|> Enum.map(fn pos -> cells |> Map.put(pos, "#") end)
|> Enum.map(fn updated_cells ->
  Stream.iterate(0, & &1 + 1)
  |> Enum.reduce_while(
  {start_pos, start_dir, MapSet.new([{start_pos, start_dir}])},
  fn _i, {pos, dir, visited} ->
    case Gallivant.update_position(pos, dir, updated_cells) do
      {new_pos, new_dir} -> 
        if MapSet.member?(visited, {new_pos, new_dir}) do
          {:halt, :loop}
        else
          {:cont, {new_pos, new_dir, visited |> MapSet.put({new_pos, new_dir})}}
        end
      :out_of_bounds ->
        {:halt, :no_loop}
    end
  end)
end)
|> Enum.filter(fn result -> result == :loop end)
|> Enum.count

IO.puts("Part 2 result: #{loop_count}")
