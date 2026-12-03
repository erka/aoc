#[tracing::instrument]
pub fn process(input: &str) -> miette::Result<String> {
    let grid: Vec<&[u8]> =
        input.lines().map(str::as_bytes).collect();
    let mut square = 0u64;
    for y in 0..(grid.len() - 1) {
        for x in 0..(grid[y].len() - 1) {
            if grid[x][y] == b'.' {
                continue;
            }
            let mut xx = x;
            let mut yy = y;
            loop {
                xx += 1;
                yy += 1;
                if yy >= grid.len() || xx >= grid[y].len() {
                    break;
                }
                if grid[xx][yy] == b'.'
                    || grid[x][yy] == b'.'
                    || grid[xx][y] == b'.'
                {
                    continue;
                }
                square += 1;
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
        "#.#.#
.....
#.#.#
.....
#.#.#
",
        "5"
    )]
    #[case(
        "#####
#####
#####
#####
#####",
        "30"
    )]
    fn test_process(
        #[case] input: &str,
        #[case] expected: String,
    ) -> miette::Result<()> {
        assert_eq!(expected, process(input)?);
        Ok(())
    }
}
