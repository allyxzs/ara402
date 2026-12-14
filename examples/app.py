import click
import requests
from flask import Flask

app = Flask(__name__)


@click.command()
def main():
    print(requests.get('https://example.invalid').status_code)
