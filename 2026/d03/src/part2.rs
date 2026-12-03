#[tracing::instrument]
pub fn process(input: &str) -> miette::Result<String> {
    let grid: Vec<&[u8]> =
        input.lines().map(str::as_bytes).collect();
    let mut square = 0u64;
    for y in 0..(grid.len() - 1) {
        for x in 0..(grid[y].len() - 1) {
            for s in
                1..(grid.len() - y).min(grid[y].len() - x)
            {
                for a in 0..s {
                    if grid[x][y + a] == b'#'
                        && grid[x + a][y + s] == b'#'
                        && grid[x + s][y + s - a] == b'#'
                        && grid[x + s - a][y] == b'#'
                    {
                        square += 1;
                    }
                }
            }
        }
    }
    Ok(square.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;
    use rstest::rstest;

    #[rstest]
    #[case(
        "#..#..#
.......
.......
#..#..#
.......
.......
#..#..#",
        "6"
    )]
    #[case(
        "..#....
....#..
.#....#
...#...
#....#.
..#....
....#..",
        "6"
    )]
    #[case(
        "#.###
.##.#
##.##
.#.#.
.##.#",
        "5"
    )]
    #[case(
        "#######
#######
#######
#######
#######
#######
#######",
        "196"
    )]
    fn test_process(
        #[case] input: &str,
        #[case] expected: String,
    ) -> miette::Result<()> {
        assert_eq!(expected, process(input)?);
        Ok(())
    }
}
