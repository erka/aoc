use itertools::Itertools;
use rustc_hash::FxHashMap;

#[tracing::instrument]
pub fn process(input: &str) -> miette::Result<String> {
    let value = input
        .lines()
        .fold(FxHashMap::default(), |mut acc, line| {
            *acc.entry(line.trim()).or_insert(0) += 1;
            acc
        })
        .iter()
        .sorted_by_key(|r| r.1)
        .rev()
        .take(3)
        .fold(1_u64, |acc, v| {
            acc * v.0.parse::<u64>().expect("valid number")
        })
        .to_string();
    Ok(value)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_process() -> miette::Result<()> {
        let input = "57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76";
        assert_eq!("186276", process(input)?);
        Ok(())
    }
}
