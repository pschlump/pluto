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

"$JAVAC" -proc:full -cp "$LIB/*" \
  -processorpath "$LIB/jmh-generator-annprocess-$JMH_VERSION.jar:$LIB/jmh-core-$JMH_VERSION.jar" \
  -processor org.openjdk.jmh.generators.BenchmarkProcessor -s "$CLASSES" -d "$CLASSES" \
  "$SCRIPT_DIR/src/main/java/search/bench/LuceneBenchmark.java"

export SEARCH_BENCH_DOCS=$DOCS
JMH_ARGS=(-wi 3 -i 5 -w 1s -r 1s -f 1)
if [[ ${QUICK:-0} == 1 ]]; then
  GO_BENCHTIME=${GO_BENCHTIME:-200ms}
  JMH_ARGS=(-wi 1 -i 2 -w 500ms -r 500ms -f 1)
else
  GO_BENCHTIME=${GO_BENCHTIME:-1s}
fi
GO_COUNT=${GO_COUNT:-1}

(
  cd "$ROOT"
  go test ./search -run '^TestBenchmarkCorpusContract$' -count=1
  go test ./search -run '^$' -bench '^BenchmarkLucene(Term|RareTerm|Prefix|Wildcard|Fuzzy|Match|Boolean|Phrase|Vector|FilteredVector)$' \
    -benchmem -benchtime="$GO_BENCHTIME" -count="$GO_COUNT"
) | tee "$RESULTS/go.txt"

"$JAVA" -Dpluto.docs="$DOCS" -cp "$CLASSES:$LIB/*" search.bench.LuceneBenchmark verify
"$JAVA" -Dpluto.docs="$DOCS" -cp "$CLASSES:$LIB/*" search.bench.LuceneBenchmark \
  '.*LuceneBenchmark.(term|rareTerm|prefix|wildcard|fuzzy|match|bool|phrase|vector|filteredVector).*' "${JMH_ARGS[@]}" \
  | tee "$RESULTS/jmh.txt"

echo "Raw results: $RESULTS"
echo "These are workload-specific measurements, not a blanket performance claim."
