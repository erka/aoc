#[tracing::instrument]
pub fn process(input: &str) -> miette::Result<String> {
    let mut waypoints = "roygbv".chars().cycle();
    waypoints.next().unwrap(); // move robot to starting waypoint
    let mut distance = 0;
    for next in input.trim().chars() {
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
    #[case("roygbv", "11")]
    #[case("vbgyor", "30")]
    #[case("vvvvvv", "35")]
    fn test_process(
        #[case] input: &str,
        #[case] expected: String,
    ) -> miette::Result<()> {
        assert_eq!(expected, process(input)?);
        Ok(())
    }
}
