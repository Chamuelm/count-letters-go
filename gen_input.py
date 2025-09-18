import random
import string

def generate_large_file(filename, target_size_bytes=1_073_741_824, line_length=10):
    chars = string.ascii_letters  # a-zA-Z
    line = ''.join(random.choices(chars, k=line_length)) + '\n'
    line_size = len(line.encode('utf-8'))
    lines_needed = target_size_bytes // line_size

    with open(filename, 'w') as f:
        for _ in range(lines_needed):
            f.write(''.join(random.choices(chars, k=line_length)) + '\n')

if __name__ == "__main__":
    generate_large_file("large_input.txt")