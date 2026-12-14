#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
ROOT=$(cd "$SCRIPT_DIR/../.." && pwd)
CACHE="$SCRIPT_DIR/.cache"
LIB="$CACHE/lib"
CLASSES="$CACHE/classes"
RESULTS="$CACHE/results"
LUCENE_VERSION=10.5.1
JMH_VERSION=1.37
DOCS=${DOCS:-10000}

if [[ -z ${JAVA_HOME:-} && -x /opt/homebrew/opt/openjdk/bin/java ]]; then
  JAVA_HOME=/opt/homebrew/opt/openjdk
fi
JAVA=${JAVA_HOME:+$JAVA_HOME/bin/}java
JAVAC=${JAVA_HOME:+$JAVA_HOME/bin/}javac

mkdir -p "$LIB" "$CLASSES" "$RESULTS"

download() {
  local path=$1
  local file=${path##*/}
  local url="https://repo.maven.apache.org/maven2/$path"
  if [[ ! -f "$LIB/$file" ]]; then
    curl -fSL --retry 3 "$url" -o "$LIB/$file"
  fi
  if [[ ! -f "$LIB/$file.sha1" ]]; then
    curl -fSL --retry 3 "$url.sha1" -o "$LIB/$file.sha1"
  fi
  local expected actual
  expected=$(tr -d '[:space:]' < "$LIB/$file.sha1")
  actual=$(shasum -a 1 "$LIB/$file" | cut -d' ' -f1)
  if [[ $actual != "$expected" ]]; then
    echo "checksum mismatch for $file" >&2
    return 1
  fi
}

download "org/apache/lucene/lucene-core/$LUCENE_VERSION/lucene-core-$LUCENE_VERSION.jar"
download "org/apache/lucene/lucene-analysis-common/$LUCENE_VERSION/lucene-analysis-common-$LUCENE_VERSION.jar"
download "org/openjdk/jmh/jmh-core/$JMH_VERSION/jmh-core-$JMH_VERSION.jar"
download "org/openjdk/jmh/jmh-generator-annprocess/$JMH_VERSION/jmh-generator-annprocess-$JMH_VERSION.jar"
download "net/sf/jopt-simple/jopt-simple/5.0.4/jopt-simple-5.0.4.jar"
download "org/apache/commons/commons-math3/3.6.1/commons-math3-3.6.1.jar"

"$JAVAC" --release 21 -proc:full -cp "$LIB/*" \
  -processorpath "$LIB/jmh-generator-annprocess-$JMH_VERSION.jar:$LIB/jmh-core-$JMH_VERSION.jar" \
  -processor org.openjdk.jmh.generators.BenchmarkProcessor -s "$CLASSES" -d "$CLASSES" \
  "$SCRIPT_DIR/src/main/java/search/bench/LuceneBenchmark.java"

export SEARCH_BENCH_DOCS=$DOCS
if [[ ${QUICK:-0} == 1 ]]; then
  GO_BENCHTIME=${GO_BENCHTIME:-200ms}
  GO_COUNT=${GO_COUNT:-1}
  JMH_ARGS=(-wi "${JMH_WARMUPS:-1}" -i "${JMH_ITERATIONS:-2}" -w "${JMH_WARMUP_TIME:-500ms}" -r "${JMH_MEASUREMENT_TIME:-500ms}" -f "${JMH_FORKS:-1}")
else
  GO_BENCHTIME=${GO_BENCHTIME:-1s}
  GO_COUNT=${GO_COUNT:-5}
  JMH_ARGS=(-wi "${JMH_WARMUPS:-3}" -i "${JMH_ITERATIONS:-5}" -w "${JMH_WARMUP_TIME:-1s}" -r "${JMH_MEASUREMENT_TIME:-1s}" -f "${JMH_FORKS:-3}")
fi

{
  date -u '+UTC %Y-%m-%dT%H:%M:%SZ'
  git -C "$ROOT" rev-parse HEAD
  git -C "$ROOT" status --short
  go version
  go env GOOS GOARCH
  "$JAVA" -version
  uname -a
  if command -v sysctl >/dev/null 2>&1; then
    sysctl -n machdep.cpu.brand_string 2>/dev/null || true
  fi
  printf 'DOCS=%s GO_BENCHTIME=%s GO_COUNT=%s JMH_ARGS=%q\n' "$DOCS" "$GO_BENCHTIME" "$GO_COUNT" "${JMH_ARGS[*]}"
} > "$RESULTS/environment.txt" 2>&1

(
  cd "$ROOT"
  go test ./search -run '^TestBenchmark(CorpusContract|VectorRecall)$' -count=1 -v
  for ((run = 1; run <= GO_COUNT; run++)); do
    echo "Go process run: $run/$GO_COUNT"
    go test ./search -run '^$' -bench '^BenchmarkLucene(Term|RareTerm|Prefix|Wildcard|Fuzzy|Match|Boolean|Phrase|Vector|VectorBroad|VectorExact|FilteredVector|FilteredVectorBroad|FilteredVectorExact)$' \
      -benchmem -benchtime="$GO_BENCHTIME" -count=1
  done
) | tee "$RESULTS/go.txt"

"$JAVA" --add-modules jdk.incubator.vector -Dpluto.docs="$DOCS" -cp "$CLASSES:$LIB/*" search.bench.LuceneBenchmark verify
if [[ ${VERIFY_ONLY:-0} == 1 ]]; then
  echo "Verification results: $RESULTS"
  exit 0
fi
"$JAVA" -Dpluto.docs="$DOCS" -cp "$CLASSES:$LIB/*" search.bench.LuceneBenchmark \
  '.*LuceneBenchmark.(term|rareTerm|prefix|wildcard|fuzzy|match|bool|phrase|vector|vectorBroad|vectorExact|filteredVector|filteredVectorBroad|filteredVectorExact).*' "${JMH_ARGS[@]}" \
  | tee "$RESULTS/jmh.txt"

(
  cd "$ROOT"
  go run ./benchmarks/lucene/summarize.go "$RESULTS/go.txt" "$RESULTS/jmh.txt"
) | tee "$RESULTS/summary.md"

echo "Raw results: $RESULTS"
echo "These are workload-specific measurements, not a blanket performance claim."
