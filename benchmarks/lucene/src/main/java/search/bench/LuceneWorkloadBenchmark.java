/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search.bench;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Comparator;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.stream.Stream;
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
import org.apache.lucene.index.LeafReaderContext;
import org.apache.lucene.index.IndexWriterConfig;
import org.apache.lucene.index.Term;
import org.apache.lucene.index.VectorSimilarityFunction;
import org.apache.lucene.search.BooleanClause.Occur;
import org.apache.lucene.search.BooleanQuery;
import org.apache.lucene.search.DocIdSetIterator;
import org.apache.lucene.search.VectorScorer;
import org.apache.lucene.search.IndexSearcher;
import org.apache.lucene.search.KnnFloatVectorQuery;
import org.apache.lucene.search.PhraseQuery;
import org.apache.lucene.search.Query;
import org.apache.lucene.search.SearcherFactory;
import org.apache.lucene.search.SearcherManager;
import org.apache.lucene.search.TermQuery;
import org.apache.lucene.search.TopDocs;
import org.apache.lucene.store.ByteBuffersDirectory;
import org.apache.lucene.store.Directory;
import org.apache.lucene.store.NIOFSDirectory;
import org.openjdk.jmh.annotations.Benchmark;
import org.openjdk.jmh.annotations.BenchmarkMode;
import org.openjdk.jmh.annotations.Fork;
import org.openjdk.jmh.annotations.Group;
import org.openjdk.jmh.annotations.GroupThreads;
import org.openjdk.jmh.annotations.Level;
import org.openjdk.jmh.annotations.Measurement;
import org.openjdk.jmh.annotations.Mode;
import org.openjdk.jmh.annotations.OutputTimeUnit;
import org.openjdk.jmh.annotations.Scope;
import org.openjdk.jmh.annotations.Setup;
import org.openjdk.jmh.annotations.State;
import org.openjdk.jmh.annotations.TearDown;
import org.openjdk.jmh.annotations.Warmup;

@OutputTimeUnit(TimeUnit.MICROSECONDS)
@Fork(value = 1, jvmArgsAppend = {"-Xms64m", "-Xmx2g", "--add-modules", "jdk.incubator.vector"})
public class LuceneWorkloadBenchmark {
  private static final String[] TOPICS = {
    "database", "search", "vector", "graph", "storage", "index", "ranking", "retrieval"
  };
  private static final String[] MODIFIERS = {
    "fast", "embedded", "reliable", "compressed", "concurrent", "generic"
  };

  @State(Scope.Benchmark)
  public static class QueryState {
    private Directory directory;
    private DirectoryReader reader;
    private IndexSearcher searcher;
    private Query common;
    private Query bool;
    private Query phrase;
    private Query vector;

    @Setup(Level.Trial)
    public void setUp() throws IOException {
      int documentCount = documentCount();
      directory = new ByteBuffersDirectory();
      buildIndex(directory, documentCount);
      reader = DirectoryReader.open(directory);
      searcher = new IndexSearcher(reader);
      common = new TermQuery(new Term("body", "search"));
      bool =
          new BooleanQuery.Builder()
              .add(common, Occur.MUST)
              .add(new TermQuery(new Term("category", "even")), Occur.FILTER)
              .build();
      phrase = new PhraseQuery("body", "embedded", "search");
      vector = new KnnFloatVectorQuery("embedding", vector(17), 10);
      int commonCount = searcher.count(common);
      int phraseCount = searcher.count(phrase);
      if (commonCount != expectedCommonTerms(documentCount)
          || phraseCount != (documentCount + 2) / 3) {
        throw new IllegalStateException(
            "query corpus mismatch: docs="
                + reader.numDocs()
                + " common="
                + commonCount
                + " phrase="
                + phraseCount
                + " embedded="
                + searcher.count(new TermQuery(new Term("body", "embedded"))));
      }
      TopDocs nearest = searcher.search(vector, 10);
      if (nearest.scoreDocs.length != 10 || nearest.scoreDocs[0].doc != 17) {
        throw new IllegalStateException("query vector corpus mismatch");
      }
      recordRSS();
    }

    @TearDown(Level.Trial)
    public void tearDown() throws IOException {
      reader.close();
      directory.close();
    }
  }

  @State(Scope.Benchmark)
  public static class DurableState {
    private Path path;
    private Directory directory;
    private IndexWriter writer;
    private SearcherManager manager;
    private int nextID;

    @Setup(Level.Trial)
    public void setUp() throws IOException {
      path = Files.createTempDirectory("pluto-lucene-durable-");
      directory = new NIOFSDirectory(path);
      nextID = documentCount();
      buildIndex(directory, nextID);
      writer = new IndexWriter(directory, writerConfig());
      manager = new SearcherManager(writer, new SearcherFactory());
      IndexSearcher searcher = manager.acquire();
      try {
        int count = searcher.count(new TermQuery(new Term("body", "search")));
        if (count != expectedCommonTerms(nextID)) {
          throw new IllegalStateException("durable corpus mismatch: " + count);
        }
      } finally {
        manager.release(searcher);
      }
    }

    @TearDown(Level.Trial)
    public void tearDown() throws IOException {
      manager.close();
      writer.close();
      directory.close();
      deleteTree(path);
    }
  }

  @State(Scope.Benchmark)
  public static class ColdState {
    private Path path;
    private int documents;

    @Setup(Level.Trial)
    public void setUp() throws IOException {
      documents = documentCount();
      path = Files.createTempDirectory("pluto-lucene-cold-");
      try (Directory directory = new NIOFSDirectory(path)) {
        buildIndex(directory, documents);
      }
    }

    @TearDown(Level.Trial)
    public void tearDown() throws IOException {
      deleteTree(path);
    }
  }

  @State(Scope.Benchmark)
  public static class IndexBuildState {
    private ArrayList<Document> source;
    private Path path;

    @Setup(Level.Trial)
    public void setUp() {
      int documents = documentCount();
      source = new ArrayList<>(documents);
      for (int number = 0; number < documents; number++) {
        source.add(document(number));
      }
    }

    @Setup(Level.Invocation)
    public void createDirectory() throws IOException {
      path = Files.createTempDirectory("pluto-lucene-build-");
    }

    @TearDown(Level.Invocation)
    public void tearDown() throws IOException {
      deleteTree(path);
    }
  }

  @State(Scope.Benchmark)
  public static class ConcurrentState {
    private Directory directory;
    private IndexWriter writer;
    private SearcherManager manager;
    private Query common;
    private AtomicInteger nextID;

    @Setup(Level.Trial)
    public void setUp() throws IOException {
      int documents = documentCount();
      directory = new ByteBuffersDirectory();
      buildIndex(directory, documents);
      writer = new IndexWriter(directory, writerConfig());
      manager = new SearcherManager(writer, new SearcherFactory());
      common = new TermQuery(new Term("body", "search"));
      nextID = new AtomicInteger(documents);
    }

    @TearDown(Level.Trial)
    public void tearDown() throws IOException {
      manager.close();
      writer.close();
      directory.close();
    }
  }

  @Benchmark
  @BenchmarkMode(Mode.SampleTime)
  @Warmup(iterations = 3, time = 200, timeUnit = TimeUnit.MILLISECONDS)
  @Measurement(iterations = 5, time = 500, timeUnit = TimeUnit.MILLISECONDS)
  public TopDocs queryCommon(QueryState state) throws IOException {
    return state.searcher.search(state.common, 10);
  }

  @Benchmark
  @BenchmarkMode(Mode.SampleTime)
  @Warmup(iterations = 3, time = 200, timeUnit = TimeUnit.MILLISECONDS)
  @Measurement(iterations = 5, time = 500, timeUnit = TimeUnit.MILLISECONDS)
  public TopDocs queryBoolean(QueryState state) throws IOException {
    return state.searcher.search(state.bool, 10);
  }

  @Benchmark
  @BenchmarkMode(Mode.SampleTime)
  @Warmup(iterations = 3, time = 200, timeUnit = TimeUnit.MILLISECONDS)
  @Measurement(iterations = 5, time = 500, timeUnit = TimeUnit.MILLISECONDS)
  public TopDocs queryPhrase(QueryState state) throws IOException {
    return state.searcher.search(state.phrase, 10);
  }

  @Benchmark
  @BenchmarkMode(Mode.SampleTime)
  @Warmup(iterations = 3, time = 200, timeUnit = TimeUnit.MILLISECONDS)
  @Measurement(iterations = 5, time = 500, timeUnit = TimeUnit.MILLISECONDS)
  public TopDocs queryVector(QueryState state) throws IOException {
    return state.searcher.search(state.vector, 10);
  }

  @Benchmark
  @BenchmarkMode(Mode.SampleTime)
  @Warmup(iterations = 3, time = 200, timeUnit = TimeUnit.MILLISECONDS)
  @Measurement(iterations = 5, time = 500, timeUnit = TimeUnit.MILLISECONDS)
  public int[] queryVectorExact(QueryState state) throws IOException {
    float[] query = vector(17);
    int[] bestDocuments = new int[10];
    float[] bestScores = new float[10];
    int count = 0;
    for (LeafReaderContext leaf : state.reader.leaves()) {
      FloatVectorValues values = leaf.reader().getFloatVectorValues("embedding");
      if (values == null) {
        continue;
      }
      VectorScorer scorer = values.scorer(query);
      var documents = scorer.iterator();
      for (int doc = documents.nextDoc(); doc != DocIdSetIterator.NO_MORE_DOCS; doc = documents.nextDoc()) {
        int document = leaf.docBase + doc;
        float score = scorer.score();
        if (count == 10 && !betterExact(document, score, bestDocuments[count - 1], bestScores[count - 1])) {
          continue;
        }
        int position = Math.min(count, 9);
        while (position > 0 && betterExact(document, score, bestDocuments[position - 1], bestScores[position - 1])) {
          if (position < 10) {
            bestDocuments[position] = bestDocuments[position - 1];
            bestScores[position] = bestScores[position - 1];
          }
          position--;
        }
        bestDocuments[position] = document;
        bestScores[position] = score;
        if (count < 10) {
          count++;
        }
      }
    }
    if (count != 10 || bestDocuments[0] != 17) {
      throw new IllegalStateException("exact vector contract failed");
    }
    return count == 10 ? bestDocuments : Arrays.copyOf(bestDocuments, count);
  }

  private static boolean betterExact(int document, float score, int otherDocument, float otherScore) {
    return score > otherScore || score == otherScore && document < otherDocument;
  }

  @Benchmark
  @BenchmarkMode(Mode.SingleShotTime)
  @OutputTimeUnit(TimeUnit.MILLISECONDS)
  @Warmup(iterations = 0)
  @Measurement(iterations = 1)
  public int durableIndexBuild(IndexBuildState state) throws IOException {
    try (Directory directory = new NIOFSDirectory(state.path);
        IndexWriter writer = new IndexWriter(directory, writerConfig())) {
      for (Document document : state.source) {
        writer.addDocument(document);
      }
      writer.commit();
      try (DirectoryReader reader = DirectoryReader.open(directory)) {
        int count = new IndexSearcher(reader).count(new TermQuery(new Term("body", "search")));
        if (count != expectedCommonTerms(state.source.size())) {
          throw new IllegalStateException("durable-build corpus mismatch: " + count);
        }
      }
      return state.source.size();
    }
  }

  @Benchmark
  @BenchmarkMode(Mode.SampleTime)
  @Warmup(iterations = 1, time = 200, timeUnit = TimeUnit.MILLISECONDS)
  @Measurement(iterations = 5, time = 500, timeUnit = TimeUnit.MILLISECONDS)
  public int durableCommit(DurableState state) throws IOException {
    int id = state.nextID++;
    state.writer.addDocument(document(id));
    state.writer.commit();
    return id;
  }

  @Benchmark
  @BenchmarkMode(Mode.SampleTime)
  @Warmup(iterations = 1, time = 200, timeUnit = TimeUnit.MILLISECONDS)
  @Measurement(iterations = 5, time = 500, timeUnit = TimeUnit.MILLISECONDS)
  public int durableRefresh(DurableState state) throws IOException {
    int id = state.nextID++;
    state.writer.addDocument(document(id));
    state.manager.maybeRefreshBlocking();
    return id;
  }

  @Benchmark
  @BenchmarkMode(Mode.SingleShotTime)
  @OutputTimeUnit(TimeUnit.MILLISECONDS)
  @Warmup(iterations = 0)
  @Measurement(iterations = 1)
  public int coldOpen(ColdState state) throws IOException {
    try (Directory directory = new NIOFSDirectory(state.path);
        IndexWriter writer = new IndexWriter(directory, writerConfig());
        DirectoryReader reader = DirectoryReader.open(writer)) {
      IndexSearcher searcher = new IndexSearcher(reader);
      int count = searcher.count(new TermQuery(new Term("body", "search")));
      if (count != expectedCommonTerms(state.documents)) {
        throw new IllegalStateException("cold-open corpus mismatch: " + count);
      }
      return count;
    }
  }

  @Benchmark
  @Group("concurrent")
  @GroupThreads(4)
  @BenchmarkMode(Mode.SampleTime)
  @Warmup(iterations = 1, time = 200, timeUnit = TimeUnit.MILLISECONDS)
  @Measurement(iterations = 5, time = 500, timeUnit = TimeUnit.MILLISECONDS)
  public TopDocs concurrentReader(ConcurrentState state) throws IOException {
    IndexSearcher searcher = state.manager.acquire();
    try {
      return searcher.search(state.common, 10);
    } finally {
      state.manager.release(searcher);
    }
  }

  @Benchmark
  @Group("concurrent")
  @GroupThreads(1)
  @BenchmarkMode(Mode.SampleTime)
  @Warmup(iterations = 1, time = 200, timeUnit = TimeUnit.MILLISECONDS)
  @Measurement(iterations = 5, time = 500, timeUnit = TimeUnit.MILLISECONDS)
  public int concurrentWriter(ConcurrentState state) throws IOException {
    int id = state.nextID.getAndIncrement();
    state.writer.addDocument(document(id));
    state.manager.maybeRefreshBlocking();
    return id;
  }

  private static void recordRSS() throws IOException {
    String output = System.getProperty("pluto.workload.rss");
    if (output == null || output.isEmpty()) {
      return;
    }
    Process process = new ProcessBuilder("ps", "-o", "rss=", "-p", Long.toString(ProcessHandle.current().pid())).start();
    String value;
    try {
      value = new String(process.getInputStream().readAllBytes()).trim();
      int status = process.waitFor();
      if (status != 0) {
        throw new IOException("ps exited " + status);
      }
    } catch (InterruptedException interrupted) {
      Thread.currentThread().interrupt();
      throw new IOException(interrupted);
    }
    long bytes = Long.parseLong(value) * 1024;
    Files.writeString(Path.of(output), Long.toString(bytes));
  }

  private static int documentCount() {
    return Integer.getInteger("pluto.docs", 10_000);
  }

  private static int expectedCommonTerms(int documents) {
    int count = 0;
    for (int number = 0; number < documents; number++) {
      if (number % 8 == 1 || number % 8 == 5 || number % 3 == 0) {
        count++;
      }
    }
    return count;
  }

  private static IndexWriterConfig writerConfig() {
    return new IndexWriterConfig(new StandardAnalyzer());
  }

  private static void buildIndex(Directory directory, int documents) throws IOException {
    try (IndexWriter writer = new IndexWriter(directory, writerConfig())) {
      for (int number = 0; number < documents; number++) {
        writer.addDocument(document(number));
      }
      writer.commit();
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

  private static void deleteTree(Path path) throws IOException {
    if (path == null || !Files.exists(path)) {
      return;
    }
    try (Stream<Path> paths = Files.walk(path)) {
      for (Path entry : paths.sorted(Comparator.reverseOrder()).toList()) {
        Files.deleteIfExists(entry);
      }
    }
  }

  public static void main(String[] args) throws Exception {
    org.openjdk.jmh.Main.main(args);
  }
}
