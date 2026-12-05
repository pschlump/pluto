/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search.bench;

import java.io.IOException;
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
import org.apache.lucene.index.IndexWriterConfig;
import org.apache.lucene.index.Term;
import org.apache.lucene.index.VectorSimilarityFunction;
import org.apache.lucene.search.BooleanClause.Occur;
import org.apache.lucene.search.BooleanQuery;
import org.apache.lucene.search.FuzzyQuery;
import org.apache.lucene.search.IndexSearcher;
import org.apache.lucene.search.KnnFloatVectorQuery;
import org.apache.lucene.search.PhraseQuery;
import org.apache.lucene.search.PrefixQuery;
import org.apache.lucene.search.Query;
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
@Fork(value = 1, jvmArgsAppend = {"-Xms2g", "-Xmx2g"})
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
    return searcher.search(new KnnFloatVectorQuery("embedding", vector, 10), 10);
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
    TopDocs nearest = searcher.search(new KnnFloatVectorQuery("embedding", vector, 100), 100);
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
    if (documentCount == 10_000) {
      System.out.printf(
          "Lucene contract: docs=%d term=5001 rare=1 prefix=5001 wildcard=5001 fuzzy=5001 phrase=3334 vectorTop=17%n", documentCount);
    }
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
