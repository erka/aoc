#[tracing::instrument]
pub fn process(input: &str) -> miette::Result<String> {
    // Physical position of each byte in the "roygbv" cycle.
    const POSITION: [u8; 256] = {
        let mut table = [u8::MAX; 256];
        table[b'r' as usize] = 0;
        table[b'o' as usize] = 1;
        table[b'y' as usize] = 2;
        table[b'g' as usize] = 3;
        table[b'b' as usize] = 4;
        table[b'v' as usize] = 5;
        table
    };

    // Steps needed to move from one waypoint to another. Staying put costs a
    // full cycle because the robot always advances to the next waypoint first.
    const STEP: [[u8; 6]; 6] = {
        let mut table = [[0u8; 6]; 6];
        let mut current = 0;
        while current < 6 {
            let mut target = 0;
            while target < 6 {
                let mut step = (target + 6 - current) % 6;
                if step == 0 {
                    step = 6;
                }
                table[current][target] = step as u8;
                target += 1;
            }
            current += 1;
        }
        table
    };

    let mut current = 0; // the robot starts at 'r'
    let mut distance = 0u64;

    for &b in input.trim().as_bytes() {
        let target = POSITION[b as usize];
        if target == u8::MAX {
            continue;
        }

        distance +=
            STEP[current as usize][target as usize] as u64;
        current = target;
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
