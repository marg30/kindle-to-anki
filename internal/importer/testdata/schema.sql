CREATE TABLE WORDS (
    id TEXT PRIMARY KEY,
    word TEXT,
    stem TEXT,
    lang TEXT,
    category INTEGER,
    timestamp INTEGER,
    profileid INTEGER
);

CREATE TABLE BOOK_INFO (
    id TEXT PRIMARY KEY,
    asin TEXT,
    guid TEXT,
    lang TEXT,
    title TEXT,
    authors TEXT
);

CREATE TABLE LOOKUPS (
    id TEXT PRIMARY KEY,
    word_key TEXT,
    book_key TEXT,
    dict_key TEXT,
    pos TEXT,
    usage TEXT,
    timestamp INTEGER,

    FOREIGN KEY (word_key) REFERENCES WORDS(id),
    FOREIGN KEY (book_key) REFERENCES BOOK_INFO(id)
);