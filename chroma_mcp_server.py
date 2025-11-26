#!/usr/bin/env python3
"""
Chroma MCP Server - A Model Context Protocol server for ChromaDB
"""

import asyncio
import json
from typing import Any, Optional, Sequence
from mcp.server import Server
from mcp.server.stdio import stdio_server
from mcp.types import Tool, TextContent
import chromadb
from chromadb.config import Settings

# Initialize Chroma client
chroma_client = None
current_collection = None

def get_chroma_client():
    """Get or create Chroma client"""
    global chroma_client
    if chroma_client is None:
        chroma_client = chromadb.Client(Settings(
            anonymized_telemetry=False,
            allow_reset=True
        ))
    return chroma_client

# Create MCP server
app = Server("chroma-mcp-server")

@app.list_tools()
async def list_tools() -> Sequence[Tool]:
    """List available Chroma tools"""
    return [
        Tool(
            name="create_collection",
            description="Create a new Chroma collection for storing embeddings",
            inputSchema={
                "type": "object",
                "properties": {
                    "name": {
                        "type": "string",
                        "description": "Name of the collection to create"
                    },
                    "metadata": {
                        "type": "object",
                        "description": "Optional metadata for the collection",
                        "default": {}
                    }
                },
                "required": ["name"]
            }
        ),
        Tool(
            name="list_collections",
            description="List all available Chroma collections",
            inputSchema={
                "type": "object",
                "properties": {}
            }
        ),
        Tool(
            name="add_documents",
            description="Add documents to a Chroma collection with automatic embedding",
            inputSchema={
                "type": "object",
                "properties": {
                    "collection_name": {
                        "type": "string",
                        "description": "Name of the collection to add documents to"
                    },
                    "documents": {
                        "type": "array",
                        "items": {"type": "string"},
                        "description": "List of document texts to add"
                    },
                    "ids": {
                        "type": "array",
                        "items": {"type": "string"},
                        "description": "List of unique IDs for each document"
                    },
                    "metadatas": {
                        "type": "array",
                        "items": {"type": "object"},
                        "description": "Optional metadata for each document",
                        "default": []
                    }
                },
                "required": ["collection_name", "documents", "ids"]
            }
        ),
        Tool(
            name="query_collection",
            description="Query a Chroma collection to find similar documents",
            inputSchema={
                "type": "object",
                "properties": {
                    "collection_name": {
                        "type": "string",
                        "description": "Name of the collection to query"
                    },
                    "query_texts": {
                        "type": "array",
                        "items": {"type": "string"},
                        "description": "Query texts to search for"
                    },
                    "n_results": {
                        "type": "integer",
                        "description": "Number of results to return",
                        "default": 5
                    }
                },
                "required": ["collection_name", "query_texts"]
            }
        ),
        Tool(
            name="get_collection",
            description="Get details about a specific collection",
            inputSchema={
                "type": "object",
                "properties": {
                    "name": {
                        "type": "string",
                        "description": "Name of the collection"
                    }
                },
                "required": ["name"]
            }
        ),
        Tool(
            name="delete_collection",
            description="Delete a Chroma collection",
            inputSchema={
                "type": "object",
                "properties": {
                    "name": {
                        "type": "string",
                        "description": "Name of the collection to delete"
                    }
                },
                "required": ["name"]
            }
        )
    ]

@app.call_tool()
async def call_tool(name: str, arguments: Any) -> Sequence[TextContent]:
    """Handle tool calls"""
    try:
        client = get_chroma_client()
        
        if name == "create_collection":
            collection_name = arguments["name"]
            metadata = arguments.get("metadata", {})
            collection = client.create_collection(
                name=collection_name,
                metadata=metadata
            )
            return [TextContent(
                type="text",
                text=f"Successfully created collection '{collection_name}'"
            )]
        
        elif name == "list_collections":
            collections = client.list_collections()
            collection_names = [col.name for col in collections]
            return [TextContent(
                type="text",
                text=f"Available collections: {', '.join(collection_names) if collection_names else 'None'}"
            )]
        
        elif name == "add_documents":
            collection_name = arguments["collection_name"]
            documents = arguments["documents"]
            ids = arguments["ids"]
            metadatas = arguments.get("metadatas", [])
            
            collection = client.get_collection(name=collection_name)
            collection.add(
                documents=documents,
                ids=ids,
                metadatas=metadatas if metadatas else None
            )
            return [TextContent(
                type="text",
                text=f"Successfully added {len(documents)} documents to collection '{collection_name}'"
            )]
        
        elif name == "query_collection":
            collection_name = arguments["collection_name"]
            query_texts = arguments["query_texts"]
            n_results = arguments.get("n_results", 5)
            
            collection = client.get_collection(name=collection_name)
            results = collection.query(
                query_texts=query_texts,
                n_results=n_results
            )
            
            result_text = f"Query results for '{query_texts[0]}':\n\n"
            for i, (doc, distance, metadata) in enumerate(zip(
                results['documents'][0],
                results['distances'][0],
                results['metadatas'][0]
            )):
                result_text += f"{i+1}. Document: {doc}\n"
                result_text += f"   Distance: {distance:.4f}\n"
                result_text += f"   Metadata: {metadata}\n\n"
            
            return [TextContent(type="text", text=result_text)]
        
        elif name == "get_collection":
            collection_name = arguments["name"]
            collection = client.get_collection(name=collection_name)
            count = collection.count()
            return [TextContent(
                type="text",
                text=f"Collection '{collection_name}' contains {count} documents"
            )]
        
        elif name == "delete_collection":
            collection_name = arguments["name"]
            client.delete_collection(name=collection_name)
            return [TextContent(
                type="text",
                text=f"Successfully deleted collection '{collection_name}'"
            )]
        
        else:
            return [TextContent(
                type="text",
                text=f"Unknown tool: {name}"
            )]
    
    except Exception as e:
        return [TextContent(
            type="text",
            text=f"Error: {str(e)}"
        )]

async def main():
    """Run the MCP server"""
    async with stdio_server() as (read_stream, write_stream):
        await app.run(
            read_stream,
            write_stream,
            app.create_initialization_options()
        )

if __name__ == "__main__":
    asyncio.run(main())
