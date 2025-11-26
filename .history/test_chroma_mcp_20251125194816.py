#!/usr/bin/env python3
"""
Test script to demonstrate Chroma MCP Server capabilities
"""

import asyncio
import json
from mcp import ClientSession, StdioServerParameters
from mcp.client.stdio import stdio_client

async def test_chroma_mcp():
    """Test the Chroma MCP server"""
    
    # Create server parameters
    server_params = StdioServerParameters(
        command="python",
        args=["chroma_mcp_server.py"],
        env=None
    )
    
    print("🚀 Starting Chroma MCP Server...\n")
    
    async with stdio_client(server_params) as (read, write):
        async with ClientSession(read, write) as session:
            # Initialize the session
            await session.initialize()
            
            print("✅ MCP Server initialized successfully!\n")
            
            # List available tools
            print("📋 Listing available tools...")
            tools = await session.list_tools()
            print(f"\nAvailable tools ({len(tools.tools)}):")
            for tool in tools.tools:
                print(f"  • {tool.name}: {tool.description}")
            
            print("\n" + "="*60)
            print("🧪 DEMONSTRATION: Creating and querying a collection")
            print("="*60 + "\n")
            
            # 1. Create a collection
            print("1️⃣ Creating a new collection called 'holiday-memories'...")
            result = await session.call_tool(
                "create_collection",
                arguments={"name": "holiday-memories"}
            )
            print(f"   Result: {result.content[0].text}\n")
            
            # 2. List collections
            print("2️⃣ Listing all collections...")
            result = await session.call_tool(
                "list_collections",
                arguments={}
            )
            print(f"   Result: {result.content[0].text}\n")
            
            # 3. Add documents
            print("3️⃣ Adding holiday-themed documents...")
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
            
            result = await session.call_tool(
                "add_documents",
                arguments={
                    "collection_name": "holiday-memories",
                    "documents": documents,
                    "ids": ids,
                    "metadatas": metadatas
                }
            )
            print(f"   Result: {result.content[0].text}\n")
            
            # 4. Query the collection
            print("4️⃣ Querying for holidays with family gatherings...")
            result = await session.call_tool(
                "query_collection",
                arguments={
                    "collection_name": "holiday-memories",
                    "query_texts": ["family celebrations and gatherings"],
                    "n_results": 3
                }
            )
            print(f"   Results:\n{result.content[0].text}")
            
            # 5. Get collection info
            print("5️⃣ Getting collection information...")
            result = await session.call_tool(
                "get_collection",
                arguments={"name": "holiday-memories"}
            )
            print(f"   Result: {result.content[0].text}\n")
            
            print("="*60)
            print("✨ Demonstration complete!")
            print("="*60)

if __name__ == "__main__":
    asyncio.run(test_chroma_mcp())
