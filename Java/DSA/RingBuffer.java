
class LogEntry {

    private final String message;
    private final long timestamp;

    public LogEntry(String message, long timestamp) {
        this.message = message;
        this.timestamp = timestamp;
    }

    public String getMessage() {
        return message;
    }

    public long getTimestamp() {
        return timestamp;
    }
}

public class RingBuffer {

    private static final int STATIC_INTERNAL_CAPACITY = 5;

    private final LogEntry[] data;
    private final int size;

    private int head = 0;
    private int count = 0;

    private long totalReceived = 0;
    private long totalEvicted = 0;

    public RingBuffer(int capacity) {

        if (capacity <= 0) {
            throw new IllegalArgumentException(
                    "Capacity must be greater than zero"
            );
        }

        this.size = capacity;
        this.data = new LogEntry[capacity];
    }

    public RingBuffer() {
        this(STATIC_INTERNAL_CAPACITY);
    }

    public void append(LogEntry entry) {

        if (entry == null) {
            throw new IllegalArgumentException(
                    "Log entry cannot be null"
            );
        }

        if (count == size) {
            totalEvicted++;
        } else {
            count++;
        }

        data[head] = entry;
        head = (head + 1) % size;

        totalReceived++;
    }

    public LogEntry get(int index) {

        if (index < 0 || index >= count) {
            throw new IndexOutOfBoundsException(
                    "Index out of bounds"
            );
        }

        int oldest = (head - count + size) % size;
        int physicalIndex = (oldest + index) % size;

        return data[physicalIndex];
    }

    public int length() {
        return count;
    }

    public int capacity() {
        return size;
    }

    public long getTotalReceived() {
        return totalReceived;
    }

    public long getTotalEvicted() {
        return totalEvicted;
    }

    public LogEntry[] snapshot() {

        LogEntry[] snapshot = new LogEntry[count];

        for (int i = 0; i < count; i++) {
            snapshot[i] = get(i);
        }

        return snapshot;
    }

    public static void main(String[] args) {

        RingBuffer ringBuffer = new RingBuffer(5);

        for (int i = 1; i <= 7; i++) {
            ringBuffer.append(
                    new LogEntry(
                            "Log message " + i,
                            System.currentTimeMillis()
                    )
            );
        }

        System.out.println("First snapshot:");

        for (LogEntry entry : ringBuffer.snapshot()) {
            System.out.println(entry.getMessage());
        }

        for (int i = 8; i <= 14; i++) {
            ringBuffer.append(
                    new LogEntry(
                            "Log message " + i,
                            System.currentTimeMillis()
                    )
            );
        }

        System.out.println("\nSecond snapshot:");

        for (LogEntry entry : ringBuffer.snapshot()) {
            System.out.println(entry.getMessage());
        }

        System.out.println(
                "\nCapacity: " + ringBuffer.capacity()
        );

        System.out.println(
                "Retained: " + ringBuffer.length()
        );

        System.out.println(
                "Received: " + ringBuffer.getTotalReceived()
        );

        System.out.println(
                "Evicted: " + ringBuffer.getTotalEvicted()
        );
    }
}
