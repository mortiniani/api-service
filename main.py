import logging
import os
from api_service.config import Config
from api_service.server import create_server
from api_service.handlers import initialize_handlers

def main():
    # Set up logging configuration
    logging.basicConfig(
        format="%(asctime)s - %(name)s - %(levelname)s - %(message)s",
        level=logging.INFO
    )

    config = Config()
    server = create_server(config)

    # Initialize API handlers
    initialize_handlers(server)

    # Start the server
    if __name__ == "__main__":
        server.run(host="0.0.0.0", port=int(os.environ.get("PORT", 5000)))

if __name__ == "__main__":
    main()