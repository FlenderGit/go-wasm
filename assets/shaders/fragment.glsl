#version 300 es
precision mediump float;

in vec2 TexCoord;
in vec3 Normal;
in vec3 FragPos;

out vec4 FragColor;

uniform sampler2D texture0;
uniform vec3 lightPos;

void main()
{
    if (!gl_FrontFacing) {
        discard;
    }

    vec4 blockColor = texture(texture0, TexCoord);

    vec3 lightDir = normalize(lightPos - FragPos);
    vec3 norm = normalize(Normal);
    float diff = max(dot(norm, lightDir), 0.0);

    float ambient = 0.3;
    float lighting = ambient + (1.0 - ambient) * diff;
    FragColor = vec4(blockColor.rgb * lighting, blockColor.a);
}
