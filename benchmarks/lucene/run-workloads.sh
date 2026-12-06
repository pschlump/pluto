#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
ROOT=$(cd "$SCRIPT_DIR/../.." && pwd)
CACHE="$SCRIPT_DIR/.cache"
LIB="$CACHE/lib"
CLASSES="$CACHE/classes"
RESULTS=${WORKLOAD_RESULTS:-$CACHE/results/workloads}
LUCENE_VERSION=10.5.1
JMH_VERSION=1.37
DOCS=${DOCS:-10000}
if [[ ${QUICK:-0} == 1 ]]; then
  TRIALS=${TRIALS:-1}
else
  TRIALS=${TRIALS:-3}
fi

if [[ -z ${JAVA_HOME:-} && -x "$CACHE/jdk21/jdk-21.0.13.1+2/Contents/Home/bin/java" ]]; then
  JAVA_HOME="$CACHE/jdk21/jdk-21.0.13.1+2/Contents/Home"
fi
if [[ -z ${JAVA_HOME:-} && -x /opt/homebrew/opt/openjdk/bin/java ]]; then
  JAVA_HOME=/opt/homebrew/opt/openjdk
fi
JAVA=${JAVA_HOME:+$JAVA_HOME/bin/}java
JAVAC=${JAVA_HOME:+$JAVA_HOME/bin/}javac

mkdir -p "$LIB" "$CLASSES" "$CACHE/bin" "$RESULTS"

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
  "$SCRIPT_DIR/src/main/java/search/bench/LuceneBenchmark.java" \
  "$SCRIPT_DIR/src/main/java/search/bench/LuceneWorkloadBenchmark.java"
(
  cd "$ROOT"
  go build -o "$CACHE/bin/pluto-workload" ./benchmarks/lucene/workload
)

if [[ ${QUICK:-0} == 1 ]]; then
  QUERY_SAMPLES=${QUERY_SAMPLES:-1000}
  LIFECYCLE_OPS=${LIFECYCLE_OPS:-3}
  CONCURRENT_OPS=${CONCURRENT_OPS:-25}
  JMH_ARGS=(-f 1 -foe true -wi 0 -i 2 -w 100ms -r 100ms)
else
  QUERY_SAMPLES=${QUERY_SAMPLES:-10000}
  LIFECYCLE_OPS=${LIFECYCLE_OPS:-20}
  CONCURRENT_OPS=${CONCURRENT_OPS:-200}
  JMH_ARGS=(-f 1 -foe true)
fi

rm -f "$RESULTS"/go-*.json "$RESULTS"/go-*.time "$RESULTS"/java-*.json "$RESULTS"/java-*.time "$RESULTS"/java-*.txt "$RESULTS"/java-*.rss

run_with_time() {
  local output=$1
  shift
  if [[ $(uname -s) == Darwin ]]; then
    /usr/bin/time -l -o "$output" "$@"
  else
    /usr/bin/time -v -o "$output" "$@"
  fi
}

run_go() {
  local trial=$1
  echo "Workload trial $trial/$TRIALS: Go"
  run_with_time "$RESULTS/go-$trial.time" \
    "$CACHE/bin/pluto-workload" -docs "$DOCS" -query-samples "$QUERY_SAMPLES" \
    -lifecycle-ops "$LIFECYCLE_OPS" -concurrent-ops "$CONCURRENT_OPS" -readers 4 \
    -output "$RESULTS/go-$trial.json"
}

run_java() {
  local trial=$1
  echo "Workload trial $trial/$TRIALS: Lucene"
  run_with_time "$RESULTS/java-$trial.time" \
    "$JAVA" -Dpluto.docs="$DOCS" -Dpluto.workload.rss="$RESULTS/java-$trial.rss" -cp "$CLASSES:$LIB/*" search.bench.LuceneWorkloadBenchmark \
    '.*LuceneWorkloadBenchmark.*' "${JMH_ARGS[@]}" -rf json -rff "$RESULTS/java-$trial.json" \
    > "$RESULTS/java-$trial.txt" 2>&1
}

for ((trial = 1; trial <= TRIALS; trial++)); do
  if ((trial % 2 == 1)); then
    run_go "$trial"
    run_java "$trial"
  else
    run_java "$trial"
    run_go "$trial"
  fi
done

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
  printf 'DOCS=%s TRIALS=%s QUERY_SAMPLES=%s LIFECYCLE_OPS=%s CONCURRENT_OPS=%s JMH_ARGS=%q\n' \
    "$DOCS" "$TRIALS" "$QUERY_SAMPLES" "$LIFECYCLE_OPS" "$CONCURRENT_OPS" "${JMH_ARGS[*]}"
  printf 'Execution order: odd trials Go/Lucene; even trials Lucene/Go.\n'
  printf 'Lucene durable directory: NIOFSDirectory; cold-open OS caches are not dropped.\n'
} > "$RESULTS/environment.txt" 2>&1

(
  cd "$ROOT"
  go run ./benchmarks/lucene/workloadsummary -results "$RESULTS"
) | tee "$RESULTS/summary.md"

if [[ -n ${BUDGETS:-} ]]; then
  (
    cd "$ROOT"
    go run ./benchmarks/lucene/workloadbudget -results "$RESULTS" -config "$BUDGETS"
  )
fi

echo "Raw workload results: $RESULTS"
echo "These are workload-specific measurements, not a blanket performance claim."
