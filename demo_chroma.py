#!/usr/bin/env python3
"""
Simple demonstration of ChromaDB capabilities
"""

import chromadb
from chromadb.config import Settings

def main():
    print("🚀 ChromaDB Demonstration")
    print("=" * 50)

    # Initialize Chroma client
    client = chromadb.Client(Settings(
        anonymized_telemetry=False,
        allow_reset=True
    ))

    print("✅ ChromaDB client initialized")

    # Create a collection
    collection = client.create_collection("holiday-memories")
    print("✅ Created collection 'holiday-memories'")

    # Add documents
    documents = [
        "Christmas is celebrated on December 25th with family gatherings and gift exchanges.",
        "Thanksgiving is a time for gratitude, featuring turkey dinners and family reunions.",
        "Halloween on October 31st involves costumes, trick-or-treating, and spooky decorations.",
        "New Year's Eve marks the end of the year with fireworks and celebrations.",
        "Easter celebrates spring with egg hunts and family gatherings."
    ]
    ids = ["doc1", "doc2", "doc3", "doc4", "doc5"]
    metadatas = [
        {"holiday": "Christmas", "month": "December"},
        {"holiday": "Thanksgiving", "month": "November"},
        {"holiday": "Halloween", "month": "October"},
        {"holiday": "New Year", "month": "December"},
        {"holiday": "Easter", "month": "April"}
    ]

    collection.add(
        documents=documents,
        ids=ids,
        metadatas=metadatas
    )
    print(f"✅ Added {len(documents)} documents to collection")

    # Query the collection
    print("\n🔍 Querying for 'family celebrations'...")
    results = collection.query(
        query_texts=["family celebrations and gatherings"],
        n_results=3
    )

    print("\n📊 Query Results:")
    print("-" * 30)
    for i, (doc, distance, metadata) in enumerate(zip(
        results['documents'][0],
        results['distances'][0],
        results['metadatas'][0]
    )):
        print(f"{i+1}. {doc}")
        print(".4f")
        print(f"   Holiday: {metadata['holiday']}")
        print()

    # List collections
    collections = client.list_collections()
    collection_names = [col.name for col in collections]
    print(f"📋 Available collections: {', '.join(collection_names)}")

    print("\n✨ ChromaDB demonstration complete!")
    print("The MCP server is configured and ready to use these capabilities.")

if __name__ == "__main__":
    main()
