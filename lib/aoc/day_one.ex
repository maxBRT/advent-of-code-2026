defmodule Aoc.Day01 do
  def part_one(input), do: input |> parse() |> solve(:desc)

  def part_two(input), do: input |> parse() |> solve()

  defp parse(input) do
    String.split(input, "\n")
    |> List.delete("")
    |> Enum.frequencies()
    |> Map.to_list()
  end

  defp solve(program, order \\ :asc) do
    program
    |> Enum.sort_by(fn {_k, v} -> v end, order)
    |> Enum.take(3)
    |> Enum.map(fn {id, _v} -> String.to_integer(id) end)
    |> Enum.product()
  end
end
