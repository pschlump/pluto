/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search.bench;

import java.io.IOException;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashSet;
import java.util.Set;
import java.util.concurrent.TimeUnit;
import org.apache.lucene.analysis.standard.StandardAnalyzer;
import org.apache.lucene.document.Document;
import org.apache.lucene.document.Field;
import org.apache.lucene.document.KnnFloatVectorField;
import org.apache.lucene.document.StoredField;
import org.apache.lucene.document.StringField;
import org.apache.lucene.document.TextField;
import org.apache.lucene.index.DirectoryReader;
import org.apache.lucene.index.IndexWriter;
import org.apache.lucene.index.FloatVectorValues;
import org.apache.lucene.index.IndexWriterConfig;
import org.apache.lucene.index.LeafReaderContext;
import org.apache.lucene.index.Term;
import org.apache.lucene.index.VectorSimilarityFunction;
import org.apache.lucene.search.BooleanClause.Occur;
import org.apache.lucene.search.BooleanQuery;
import org.apache.lucene.search.DocIdSetIterator;
import org.apache.lucene.search.FuzzyQuery;
import org.apache.lucene.search.IndexSearcher;
import org.apache.lucene.search.KnnFloatVectorQuery;
import org.apache.lucene.search.PhraseQuery;
import org.apache.lucene.search.PrefixQuery;
import org.apache.lucene.search.Query;
import org.apache.lucene.search.VectorScorer;
import org.apache.lucene.search.WildcardQuery;
import org.apache.lucene.search.TermQuery;
import org.apache.lucene.search.TopDocs;
import org.apache.lucene.store.ByteBuffersDirectory;
import org.apache.lucene.store.Directory;
import org.openjdk.jmh.annotations.Benchmark;
import org.openjdk.jmh.annotations.BenchmarkMode;
import org.openjdk.jmh.annotations.Fork;
import org.openjdk.jmh.annotations.Level;
import org.openjdk.jmh.annotations.Measurement;
import org.openjdk.jmh.annotations.Mode;
import org.openjdk.jmh.annotations.OutputTimeUnit;
import org.openjdk.jmh.annotations.Scope;
import org.openjdk.jmh.annotations.Setup;
import org.openjdk.jmh.annotations.State;
import org.openjdk.jmh.annotations.TearDown;
import org.openjdk.jmh.annotations.Warmup;

@BenchmarkMode(Mode.Throughput)
@OutputTimeUnit(TimeUnit.MILLISECONDS)
@State(Scope.Benchmark)
@Warmup(iterations = 3, time = 1)
@Measurement(iterations = 5, time = 1)
@Fork(value = 1, jvmArgsAppend = {"-Xms2g", "-Xmx2g", "--add-modules", "jdk.incubator.vector"})
public class LuceneBenchmark {
  private static final String[] TOPICS = {
    "database", "search", "vector", "graph", "storage", "index", "ranking", "retrieval"
  };
  private static final String[] MODIFIERS = {
    "fast", "embedded", "reliable", "compressed", "concurrent", "generic"
  };

  private final int documentCount = Integer.getInteger("pluto.docs", 10_000);
  private Directory directory;
  private DirectoryReader reader;
  private IndexSearcher searcher;
  private Query term;
  private Query rareTerm;
  private Query prefix;
  private Query wildcard;
  private Query fuzzy;
  private Query filteredVector;
  private Query filteredVectorBroad;
  private Query vectorQuery;
  private Query vectorQueryBroad;
  private Query match;
  private Query bool;
  private Query phrase;
  private float[] vector;

  @Setup(Level.Trial)
  public void setUp() throws IOException {
    directory = new ByteBuffersDirectory();
    IndexWriterConfig config = new IndexWriterConfig(new StandardAnalyzer());
    try (IndexWriter writer = new IndexWriter(directory, config)) {
      for (int number = 0; number < documentCount; number++) {
        writer.addDocument(document(number));
      }
      writer.commit();
    }
    reader = DirectoryReader.open(directory);
    searcher = new IndexSearcher(reader);
    term = new TermQuery(new Term("body", "search"));
    rareTerm = new TermQuery(new Term("body", "9999"));
    prefix = new PrefixQuery(new Term("body", "sear"));
    wildcard = new WildcardQuery(new Term("body", "sea*"));
    fuzzy = new FuzzyQuery(new Term("body", "serch"), 1);
    vector = vector(17);
    filteredVector =
        new KnnFloatVectorQuery(
            "embedding", vector, 10, new TermQuery(new Term("category", "even")));
    vectorQuery = new KnnFloatVectorQuery("embedding", vector, 10);
    filteredVectorBroad =
        new KnnFloatVectorQuery(
            "embedding", vector, 100, new TermQuery(new Term("category", "even")));
    vectorQueryBroad = new KnnFloatVectorQuery("embedding", vector, 1000);
    match =
        new BooleanQuery.Builder()
            .add(new TermQuery(new Term("body", "search")), Occur.SHOULD)
            .add(new TermQuery(new Term("body", "vector")), Occur.SHOULD)
            .build();
    bool =
        new BooleanQuery.Builder()
            .add(new TermQuery(new Term("body", "search")), Occur.MUST)
            .add(new TermQuery(new Term("category", "even")), Occur.FILTER)
            .build();
    phrase = new PhraseQuery("body", "embedded", "search");
    verifyContract();
  }

  @TearDown(Level.Trial)
  public void tearDown() throws IOException {
    reader.close();
    directory.close();
  }

  @Benchmark
  public TopDocs term() throws IOException {
    return searcher.search(term, 10);
  }

  @Benchmark
  public TopDocs rareTerm() throws IOException {
    return searcher.search(rareTerm, 10);
  }

  @Benchmark
  public TopDocs prefix() throws IOException {
    return searcher.search(prefix, 10);
  }

  @Benchmark
  public TopDocs wildcard() throws IOException {
    return searcher.search(wildcard, 10);
  }

  @Benchmark
  public TopDocs fuzzy() throws IOException {
    return searcher.search(fuzzy, 10);
  }

  @Benchmark
  public TopDocs filteredVector() throws IOException {
    return searcher.search(filteredVector, 10);
  }

  @Benchmark
  public TopDocs filteredVectorBroad() throws IOException {
    return searcher.search(filteredVectorBroad, 10);
  }

  @Benchmark
  public TopDocs match() throws IOException {
    return searcher.search(match, 10);
  }

  @Benchmark
  public TopDocs bool() throws IOException {
    return searcher.search(bool, 10);
  }

  @Benchmark
  public TopDocs phrase() throws IOException {
    return searcher.search(phrase, 10);
  }

  @Benchmark
  public TopDocs vector() throws IOException {
    return searcher.search(vectorQuery, 10);
  }

  @Benchmark
  public TopDocs vectorBroad() throws IOException {
    return searcher.search(vectorQueryBroad, 10);
  }

  @Benchmark
  public int[] vectorExact() throws IOException {
    return exactVectorHits(vector, false);
  }

  @Benchmark
  public int[] filteredVectorExact() throws IOException {
    return exactVectorHits(vector, true);
  }

  private int[] exactVectorHits(float[] query, boolean even) throws IOException {
    int[] bestDocuments = new int[10];
    float[] bestScores = new float[10];
    int count = 0;
    for (LeafReaderContext leaf : reader.leaves()) {
      FloatVectorValues values = leaf.reader().getFloatVectorValues("embedding");
      if (values == null) {
        continue;
      }
      VectorScorer scorer = values.scorer(query);
      var documents = scorer.iterator();
      for (int doc = documents.nextDoc(); doc != DocIdSetIterator.NO_MORE_DOCS; doc = documents.nextDoc()) {
        int document = leaf.docBase + doc;
        if (even && document % 2 != 0) {
          continue;
        }
        float score = scorer.score();
        if (count == bestDocuments.length && !betterExactHit(document, score, bestDocuments[count - 1], bestScores[count - 1])) {
          continue;
        }
        int position = Math.min(count, bestDocuments.length - 1);
        while (position > 0 && betterExactHit(document, score, bestDocuments[position - 1], bestScores[position - 1])) {
          if (position < bestDocuments.length) {
            bestDocuments[position] = bestDocuments[position - 1];
            bestScores[position] = bestScores[position - 1];
          }
          position--;
        }
        bestDocuments[position] = document;
        bestScores[position] = score;
        if (count < bestDocuments.length) {
          count++;
        }
      }
    }
    return count == bestDocuments.length ? bestDocuments : Arrays.copyOf(bestDocuments, count);
  }

  private static boolean betterExactHit(int document, float score, int otherDocument, float otherScore) {
    return score > otherScore || score == otherScore && document < otherDocument;
  }

  private void verifyContract() throws IOException {
    if (documentCount == 10_000) {
      int termCount = searcher.count(term);
      int phraseCount = searcher.count(phrase);
      int rareCount = searcher.count(rareTerm);
      int prefixCount = searcher.count(prefix);
      int wildcardCount = searcher.count(wildcard);
      int fuzzyCount = searcher.count(fuzzy);
      if (termCount != 5_001
          || phraseCount != 3_334
          || rareCount != 1
          || prefixCount != 5_001
          || wildcardCount != 5_001
          || fuzzyCount != 5_001) {
        throw new IllegalStateException(
            "corpus mismatch: term="
                + termCount
                + " phrase="
                + phraseCount
                + " rare="
                + rareCount
                + " prefix="
                + prefixCount
                + " wildcard="
                + wildcardCount
                + " fuzzy="
                + fuzzyCount);
      }
    }
    TopDocs nearest = searcher.search(new KnnFloatVectorQuery("embedding", vector, 1000), 100);
    int id =
        searcher
            .storedFields()
            .document(nearest.scoreDocs[0].doc)
            .getField("id")
            .numericValue()
            .intValue();
    if (id != 17) {
      throw new IllegalStateException("vector corpus mismatch: nearest document=" + id);
    }
    TopDocs filtered = searcher.search(filteredVector, 10);
    for (int hit = 0; hit < filtered.scoreDocs.length; hit++) {
      String category = searcher.storedFields().document(filtered.scoreDocs[hit].doc).get("category");
      if (!category.equals("even")) {
        throw new IllegalStateException("filtered vector returned category=" + category);
      }
    }
    double vectorRecall = 0;
    double filteredRecall = 0;
    double matchedVectorRecall = 0;
    double matchedFilteredRecall = 0;
    double highVectorRecall = 0;
    double highFilteredRecall = 0;
    int queryCount = 16;
    for (int position = 0; position < queryCount; position++) {
      int queryID = (17 + position * 997) % documentCount;
      float[] query = vector(queryID);
      vectorRecall +=
          recall(
              searcher.search(new KnnFloatVectorQuery("embedding", query, 10), 10),
              exactNeighbors(query, false));
      filteredRecall +=
          recall(
              searcher.search(
                  new KnnFloatVectorQuery(
                      "embedding", query, 10, new TermQuery(new Term("category", "even"))),
                  10),
              exactNeighbors(query, true));
      matchedVectorRecall +=
          recall(
              searcher.search(new KnnFloatVectorQuery("embedding", query, 100), 10),
              exactNeighbors(query, false));
      matchedFilteredRecall +=
          recall(
              searcher.search(
                  new KnnFloatVectorQuery(
                      "embedding", query, 100, new TermQuery(new Term("category", "even"))),
                  10),
              exactNeighbors(query, true));
      highVectorRecall +=
          recall(
              searcher.search(new KnnFloatVectorQuery("embedding", query, 1000), 10),
              exactNeighbors(query, false));
      highFilteredRecall +=
          recall(
              searcher.search(
                  new KnnFloatVectorQuery(
                      "embedding", query, 1000, new TermQuery(new Term("category", "even"))),
                  10),
              exactNeighbors(query, true));
    }
    System.out.printf(
        "Lucene recall@10: vector=%.4f filtered=%.4f queries=%d%n",
        vectorRecall / queryCount, filteredRecall / queryCount, queryCount);
    System.out.printf(
        "Lucene recall@10: vector=%.4f filtered=%.4f queries=%d candidates=100%n",
        matchedVectorRecall / queryCount, matchedFilteredRecall / queryCount, queryCount);
    System.out.printf(
        "Lucene broad recall@10: vector=%.4f filtered=%.4f queries=%d candidates=1000%n",
        highVectorRecall / queryCount, highFilteredRecall / queryCount, queryCount);
    if (!Arrays.equals(exactVectorHits(vector, false), exactNeighbors(vector, false))
        || !Arrays.equals(exactVectorHits(vector, true), exactNeighbors(vector, true))) {
      throw new IllegalStateException("exact vector scorer disagrees with the brute-force oracle");
    }
    if (documentCount == 10_000) {
      System.out.printf(
          "Lucene contract: docs=%d term=5001 rare=1 prefix=5001 wildcard=5001 fuzzy=5001 phrase=3334 vectorTop=17%n", documentCount);
    }
  }

  private int[] exactNeighbors(float[] query, boolean even) {
    double[] distances = new double[documentCount];
    ArrayList<Integer> ids = new ArrayList<>(even ? (documentCount + 1) / 2 : documentCount);
    for (int number = 0; number < documentCount; number++) {
      if (even && number % 2 != 0) {
        continue;
      }
      float[] candidate = vector(number);
      double distance = 0;
      for (int dimension = 0; dimension < query.length; dimension++) {
        double difference = (double) query[dimension] - candidate[dimension];
        distance += difference * difference;
      }
      distances[number] = distance;
      ids.add(number);
    }
    ids.sort(
        (left, right) -> {
          int compared = Double.compare(distances[left], distances[right]);
          return compared != 0 ? compared : Integer.compare(left, right);
        });
    int[] result = new int[Math.min(10, ids.size())];
    for (int position = 0; position < result.length; position++) {
      result[position] = ids.get(position);
    }
    return result;
  }

  private double recall(TopDocs actual, int[] expected) throws IOException {
    Set<Integer> actualIDs = new HashSet<>();
    for (int position = 0; position < actual.scoreDocs.length; position++) {
      actualIDs.add(
          searcher
              .storedFields()
              .document(actual.scoreDocs[position].doc)
              .getField("id")
              .numericValue()
              .intValue());
    }
    int matched = 0;
    for (int id : expected) {
      if (actualIDs.contains(id)) {
        matched++;
      }
    }
    return expected.length == 0 ? 1 : (double) matched / expected.length;
  }

  private static Document document(int number) {
    String ending = number % 3 == 0 ? "embedded search" : "embedded retrieval";
    String body =
        MODIFIERS[(number / 8) % MODIFIERS.length]
            + " "
            + TOPICS[number % TOPICS.length]
            + " "
            + ending
            + " document "
            + number
            + " with "
            + TOPICS[(number * 3 + 2) % TOPICS.length]
            + " "
            + MODIFIERS[(number * 5 + 1) % MODIFIERS.length];
    String category = number % 2 == 0 ? "even" : "odd";
    Document document = new Document();
    document.add(new StoredField("id", number));
    document.add(new TextField("body", body, Field.Store.NO));
    document.add(new StringField("category", category, Field.Store.YES));
    document.add(
        new KnnFloatVectorField("embedding", vector(number), VectorSimilarityFunction.EUCLIDEAN));
    return document;
  }

  private static float[] vector(int number) {
    float[] vector = new float[16];
    for (int dimension = 0; dimension < vector.length; dimension++) {
      vector[dimension] = (float) Math.sin((number * 16 + dimension) * 0.017);
    }
    return vector;
  }

  public static void main(String[] args) throws Exception {
    if (args.length > 0 && args[0].equals("verify")) {
      LuceneBenchmark benchmark = new LuceneBenchmark();
      benchmark.setUp();
      benchmark.tearDown();
      return;
    }
    org.openjdk.jmh.Main.main(args);
  }
}
