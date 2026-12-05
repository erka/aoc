#[tracing::instrument]
pub fn process(input: &str) -> miette::Result<String> {
    let result =
        input.lines().map(solve).sum::<usize>().to_string();
    Ok(result)
}

fn solve(pattern: &str) -> usize {
    let pattern = pattern.as_bytes();
    let n = pattern.len();

    for len in 1..=n {
        let mut candidate = vec![b'?'; len];

        let mut valid = true;

        for (i, &c) in pattern.iter().enumerate() {
            if c == b'?' {
                continue;
            }

            let pos = i % len;

            if candidate[pos] == b'?' {
                candidate[pos] = c;
            } else if candidate[pos] != c {
                valid = false;
                break;
            }
        }

        if valid {
            return candidate.len();
        }
    }
    n
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_process() -> miette::Result<()> {
        let input = "rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???";
        assert_eq!("16", process(input)?);
        Ok(())
    }
}
