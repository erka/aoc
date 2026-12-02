#[tracing::instrument]
pub fn process(input: &str) -> miette::Result<String> {
    // Physical position of each waypoint in the "roygbv" cycle, indexed by
    // part 2's sort order: r, v, b, g, y, o.
    const POSITION_BY_RANK: [usize; 6] = [0, 5, 4, 3, 2, 1];
    const ORDER: [u8; 6] = *b"rvbgyo";

    let mut counts = [0u32; 256];
    for &b in input.as_bytes() {
        counts[b as usize] += 1;
    }

    let mut current = 0; // the robot starts at 'r'
    let mut distance = 0u64;

    for (rank, &b) in ORDER.iter().enumerate() {
        let count = counts[b as usize];
        if count == 0 {
            continue;
        }

        let target = POSITION_BY_RANK[rank];
        let mut step = (target + 6 - current) % 6;
        if step == 0 {
            step = 6;
        }

        distance += step as u64 + (count as u64 - 1) * 6;
        current = target;
    }

    Ok(distance.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;

    use rstest::rstest;

    #[rstest]
    #[case("vrvbvg", "33")]
    #[case("groovyyoyo", "55")]
    #[case("roygbvroygbvroygbv", "103")]
    fn test_process(
        #[case] input: &str,
        #[case] expected: String,
    ) -> miette::Result<()> {
        assert_eq!(expected, process(input)?);
        Ok(())
    }
}
