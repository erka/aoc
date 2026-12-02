#[tracing::instrument]
pub fn process(input: &str) -> miette::Result<String> {
    let mut waypoints = "roygbv".chars().cycle();
    waypoints.next().unwrap(); // move robot to starting waypoint
    let mut rearranged =
        input.trim().chars().collect::<Vec<char>>();

    rearranged.sort_by_key(|c| match c {
        'r' => 0,
        'v' => 1,
        'b' => 2,
        'g' => 3,
        'y' => 4,
        'o' => 5,
        _ => usize::MAX,
    });
    let mut distance = 0;
    for next in rearranged {
        loop {
            let current = waypoints.next().unwrap();
            distance += 1;
            if current == next {
                break;
            }
        }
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
