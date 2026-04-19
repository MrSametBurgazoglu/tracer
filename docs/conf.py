# -- Tracer Documentation Configuration -----------------------------------------

project = 'tracer'
copyright = '2026, MrSametBurgazoglu'
author = 'MrSametBurgazoglu'
license = 'Apache 2.0'

# -- General --------------------------------------------------------------------

extensions = [
    'myst_parser',
    'sphinxcontrib.mermaid',
    'sphinx.ext.autodoc',
]

templates_path = ['_templates']
exclude_patterns = ['_build', 'Thumbs.db', '.DS_Store', '.venv']

source_suffix = {
    '.md': 'markdown',
    '.rst': 'restructuredtext',
}

# -- HTML -----------------------------------------------------------------------

html_theme = 'sphinx_rtd_theme'
html_static_path = ['_static']
